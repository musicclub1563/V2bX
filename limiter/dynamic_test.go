package limiter

import (
	"sync"
	"testing"
	"time"

	"github.com/InazumaV/V2bX/api/panel"
	"github.com/InazumaV/V2bX/common/format"
	"github.com/InazumaV/V2bX/conf"
)

func newTestLimiter(nodeSpeed int, users ...panel.UserInfo) *Limiter {
	return AddLimiter("test", &conf.LimitConfig{SpeedLimit: nodeSpeed}, users, map[int]int{})
}

func cachedRate(l *Limiter, taguuid string) (int, bool) {
	v, ok := l.SpeedLimiter.Load(taguuid)
	if !ok {
		return 0, false
	}
	return v.(*speedBucket).rate, true
}

func TestDynamicSpeedLimitAppliedAndRebuilt(t *testing.T) {
	user := panel.UserInfo{Id: 1, Uuid: "uuid-1", SpeedLimit: 10} // 10 Mbit/s static
	l := newTestLimiter(0, user)
	taguuid := format.UserTag("test", user.Uuid)

	b, _ := l.CheckLimit(taguuid, "1.2.3.4", true, false)
	if b == nil {
		t.Fatal("expected a bucket for the static user limit")
	}
	if rate, ok := cachedRate(l, taguuid); !ok || rate != 10 {
		t.Fatalf("cached rate = %d, ok = %v; want 10", rate, ok)
	}

	// A dynamic limit of 2 Mbit/s is stricter than the static 10.
	if err := l.UpdateDynamicSpeedLimit("test", user.Uuid, 2, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, _ = l.CheckLimit(taguuid, "1.2.3.4", true, false)
	if rate, ok := cachedRate(l, taguuid); !ok || rate != 2 {
		t.Fatalf("cached rate after dynamic limit = %d, ok = %v; want 2", rate, ok)
	}

	// A looser dynamic limit should not override the static limit.
	if err := l.UpdateDynamicSpeedLimit("test", user.Uuid, 20, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, _ = l.CheckLimit(taguuid, "1.2.3.4", true, false)
	if rate, ok := cachedRate(l, taguuid); !ok || rate != 10 {
		t.Fatalf("cached rate after loose dynamic limit = %d, ok = %v; want 10", rate, ok)
	}
}

func TestDynamicSpeedLimitExpiryRestoresUser(t *testing.T) {
	user := panel.UserInfo{Id: 2, Uuid: "uuid-2"} // no static limit
	l := newTestLimiter(0, user)
	taguuid := format.UserTag("test", user.Uuid)

	if err := l.UpdateDynamicSpeedLimit("test", user.Uuid, 5, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	b, reject := l.CheckLimit(taguuid, "1.2.3.4", true, false)
	if reject {
		t.Fatal("user must not be rejected after a dynamic limit expires")
	}
	if b != nil {
		t.Fatal("expected no speed bucket after the dynamic limit expires")
	}
	if _, ok := l.UserLimitInfo.Load(taguuid); !ok {
		t.Fatal("user limit info must be kept after a dynamic limit expires")
	}
	v, _ := l.UserLimitInfo.Load(taguuid)
	u := v.(*UserLimitInfo)
	if u.DynamicSpeedLimit != 0 || u.ExpireTime != 0 {
		t.Fatalf("expired dynamic limit not cleared: %+v", u)
	}
}

func TestExpiryRestoresStaticLimit(t *testing.T) {
	user := panel.UserInfo{Id: 3, Uuid: "uuid-3", SpeedLimit: 8}
	l := newTestLimiter(0, user)
	taguuid := format.UserTag("test", user.Uuid)

	if err := l.UpdateDynamicSpeedLimit("test", user.Uuid, 1, time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	_, reject := l.CheckLimit(taguuid, "1.2.3.4", true, false)
	if reject {
		t.Fatal("unexpected reject")
	}
	if rate, ok := cachedRate(l, taguuid); !ok || rate != 8 {
		t.Fatalf("cached rate after expiry = %d, ok = %v; want 8", rate, ok)
	}
}

func TestDetermineSpeedLimit(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{0, 0, 0},
		{0, 5, 5},
		{7, 0, 7},
		{3, 9, 3},
		{9, 3, 3},
		{4, 4, 4},
	}
	for _, c := range cases {
		if got := determineSpeedLimit(c.a, c.b); got != c.want {
			t.Errorf("determineSpeedLimit(%d, %d) = %d; want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestSyncMapZeroValueSafe(t *testing.T) {
	// Guard against regressions where the cached bucket map is not initialised.
	l := &Limiter{
		UserOnlineIP:  new(sync.Map),
		UserLimitInfo: new(sync.Map),
		SpeedLimiter:  new(sync.Map),
		OldUserOnline: new(sync.Map),
	}
	user := panel.UserInfo{Id: 4, Uuid: "uuid-4", SpeedLimit: 1}
	l.UserLimitInfo.Store(format.UserTag("test", user.Uuid), &UserLimitInfo{UID: user.Id, SpeedLimit: 1})
	if _, reject := l.CheckLimit(format.UserTag("test", user.Uuid), "1.2.3.4", true, false); reject {
		t.Fatal("unexpected reject")
	}
}

// TestUserLimitInfoConcurrentAccess reproduces the race between the
// speed-checker goroutine (UpdateDynamicSpeedLimit/CheckLimit) and the
// per-connection hooks (SetOverLimit/ClearOverLimitOnce). It must pass under
// `go test -race`.
func TestUserLimitInfoConcurrentAccess(t *testing.T) {
	u := &UserLimitInfo{UID: 9, SpeedLimit: 10}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				switch i % 4 {
				case 0:
					u.setDynamicSpeedLimit(2, time.Now().Add(time.Hour))
				case 1:
					u.effectiveLimit(time.Now())
				case 2:
					u.SetOverLimit(true)
					u.ClearOverLimitOnce()
				case 3:
					u.IsOverLimit()
				}
			}
		}(i)
	}
	wg.Wait()
}

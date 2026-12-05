# V2bX

[![](https://img.shields.io/badge/TgChat-UnOfficialV2Board%E4%BA%A4%E6%B5%81%E7%BE%A4-green)](https://t.me/unofficialV2board)
[![](https://img.shields.io/badge/TgChat-YuzukiProjects%E4%BA%A4%E6%B5%81%E7%BE%A4-blue)](https://t.me/YuzukiProjects)

A V2board node server based on multi core, modified from XrayR.  
一个基于多种内核的V2board节点服务端，修改自XrayR，支持V2ay,Trojan,Shadowsocks协议。

**注意： 本项目需要搭配[修改版V2board](https://github.com/wyx2685/v2board)**

## 特点

* 永久开源且免费。
* 支持Vmess/Vless, Trojan， Shadowsocks, Hysteria1/2多种协议。
* 支持Vless和XTLS等新特性。
* 支持单实例对接多节点，无需重复启动。
* 支持限制在线IP。
* 支持限制Tcp连接数。
* 支持节点端口级别、用户级别限速。
* 配置简单明了。
* 修改配置自动重启实例。
* 支持多种内核，易扩展。
* 支持条件编译，可仅编译需要的内核。

## 功能介绍

| 功能        | v2ray | trojan | shadowsocks | hysteria1/2 |
|-----------|-------|--------|-------------|----------|
| 自动申请tls证书 | √     | √      | √           | √        |
| 自动续签tls证书 | √     | √      | √           | √        |
| 在线人数统计    | √     | √      | √           | √        |
| 审计规则      | √     | √      | √           | √         |
| 自定义DNS    | √     | √      | √           | √        |
| 在线IP数限制   | √     | √      | √           | √        |
| 连接数限制     | √     | √      | √           | √         |
| 跨节点IP数限制  |√      |√       |√            |√          |
| 按照用户限速    | √     | √      | √           | √         |
| 动态限速 | √     | √      | √           | √         |

## TODO

- [x] 重新实现动态限速
- [x] 完善使用文档（见下方「动态限速」与「CNB 构建与发布」）
- [x] 升级 Hysteria2 到 v2.14（已适配 ACL 引擎新 API：`acl.TranslateText` + `NewACLEngine`）

## 软件安装

### 一键安装

```
wget -N https://raw.githubusercontent.com/musicclub1563/V2bX-script/master/install.sh && bash install.sh
```

### 手动安装

[手动安装教程](https://v2bx.v-50.me/v2bx/v2bx-xia-zai-he-an-zhuang/install/manual)

## 构建
``` bash
# 通过-tags选项指定要编译的内核， 可选 xray， sing, hysteria2
GOEXPERIMENT=jsonv2 go build -v -o build_assets/V2bX -tags "sing xray hysteria2 with_quic with_grpc with_utls with_wireguard with_acme with_gvisor http2legacy" -trimpath -ldflags "-X 'github.com/InazumaV/V2bX/cmd.version=$version' -s -w -buildid="
```

## 配置文件及详细使用教程

[详细使用教程](https://v2bx.v-50.me/)

## 动态限速

动态限速可以在用户短时间内流量超过阈值时，临时降低其限速一段时间，到期后自动恢复。
在对应节点的 `LimitConfig` 中开启：

```json
{
  "LimitConfig": {
    "EnableDynamicSpeedLimit": true,
    "DynamicSpeedLimitConfig": {
      "Periodic": 60,
      "Traffic": 1073741824,
      "SpeedLimit": 10,
      "ExpireTime": 30
    }
  }
}
```

- `Periodic`：检查周期，单位秒。每个周期把上一周期累计的流量与阈值比较。
- `Traffic`：触发阈值，单位字节。上例中 1 GiB 超过即触发。
- `SpeedLimit`：触发后施加的限速，单位 Mbit/s；与节点/用户静态限速取其中较小值。
- `ExpireTime`：限速持续时间，单位分钟，到期自动恢复原限速。

说明：动态限速是在上报用户流量时累计的，因此生效延迟取决于节点的流量上报周期与 `Periodic`。
关闭 `EnableDynamicSpeedLimit` 后不会累计流量，也不会启动检查任务。

## CNB 构建与发布

仓库的 `.cnb.yml` 已把构建、测试与发布搬到本地 CNB 云原生构建：

- `main` 分支的 push 与 PR：自动执行 gofmt → vet → build → test。
- 推送 `v*` 标签：执行检查后，交叉编译各平台产物并打成 zip（含校验和），
  自动创建 Release 并上传附件，同时构建 amd64/arm64 多架构 Docker 镜像推送到 CNB 制品库。
  镜像地址：`docker.cnb.cool/${CNB_REPO_SLUG_LOWERCASE}`，标签为版本号与 `latest`。

本地构建命令：

```bash
GOEXPERIMENT=jsonv2 go build -v -o build_assets/V2bX \
  -tags "sing xray hysteria2 with_quic with_grpc with_utls with_wireguard with_acme with_gvisor http2legacy" \
  -trimpath .
```

## 免责声明

* 此项目用于本人自用，因此本人不能保证向后兼容性。
* 由于本人能力有限，不能保证所有功能的可用性，如果出现问题请在Issues反馈。
* 本人不对任何人使用本项目造成的任何后果承担责任。
* 本人比较多变，因此本项目可能会随想法或思路的变动随性更改项目结构或大规模重构代码，若不能接受请勿使用。

## 赞助

[赞助链接](https://v-50.me/)

## Thanks

* [Project X](https://github.com/XTLS/)
* [V2Fly](https://github.com/v2fly)
* [VNet-V2ray](https://github.com/ProxyPanel/VNet-V2ray)
* [Air-Universe](https://github.com/crossfw/Air-Universe)
* [XrayR](https://github.com/XrayR/XrayR)
* [sing-box](https://github.com/SagerNet/sing-box)

## Stars 增长记录

[![Stargazers over time](https://starchart.cc/wyx2685/V2bX.svg)](https://starchart.cc/wyx2685/V2bX)

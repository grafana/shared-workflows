# Changelog

## [1.2.0](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v1.1.0...docker-build-push-image/v1.2.0) (2026-12-22)


### 🎉 Features

* **docker-build-push-image:** add Cloudsmith as a registry, with build provenance ([#2423](https://github.com/grafana/shared-workflows/issues/2423)) ([e8fdde1](https://github.com/grafana/shared-workflows/commit/e8fdde19db3daeb2cdc5c55c8c0a953db2927043))

## [1.1.0](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v1.0.0...docker-build-push-image/v1.1.0) (2026-12-15)


### 🎉 Features

* **docker-build-push-image:** allow disabling qemu setup ([#2417](https://github.com/grafana/shared-workflows/issues/2417)) ([fdca89b](https://github.com/grafana/shared-workflows/commit/fdca89b301c4bb7642c9d4d987bb63c0dd234df1))

## [1.0.0](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.3.5...docker-build-push-image/v1.0.0) (2026-11-03)


### ⚠ BREAKING CHANGES

* **docker-build-push-image:** remove Docker Hub support ([#2371](https://github.com/grafana/shared-workflows/issues/2371))

### 🎉 Features

* **docker-build-push-image:** remove Docker Hub support ([#2371](https://github.com/grafana/shared-workflows/issues/2371)) ([d60d8c5](https://github.com/grafana/shared-workflows/commit/d60d8c52b8ee47d4ecd78e7ee22e2050e8e44712))

## [0.3.5](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.3.4...docker-build-push-image/v0.3.5) (2026-10-08)


### 🐛 Bug Fixes

* avoid noisy notice messages ([#2158](https://github.com/grafana/shared-workflows/issues/2158)) ([e3d8e4f](https://github.com/grafana/shared-workflows/commit/e3d8e4fc93c11a792dd548a113679a85d5b78493))
* **multiple:** bump login-to-gar to v1.0.4 for login retries ([#2339](https://github.com/grafana/shared-workflows/issues/2339)) ([adfaf42](https://github.com/grafana/shared-workflows/commit/adfaf42c5d203fa57f27e9d69133efdf98a28f8a))
* remove `s` from metadatajson ([#2086](https://github.com/grafana/shared-workflows/issues/2086)) ([8a16b96](https://github.com/grafana/shared-workflows/commit/8a16b96ee18c77596b132a2b8fac70dc6e30fd6b))


### 📝 Documentation

* **docker-build-push-image:** fix old push defaults in migration guide ([#2335](https://github.com/grafana/shared-workflows/issues/2335)) ([ca9d5e7](https://github.com/grafana/shared-workflows/commit/ca9d5e729bf73dcd1d62d25bf50da17718d54364))
* generate action and workflow input/output tables ([#2276](https://github.com/grafana/shared-workflows/issues/2276)) ([ddcc1f8](https://github.com/grafana/shared-workflows/commit/ddcc1f84239514abefa7b02481bfcc24bd88c4ca))


### 🔧 Miscellaneous Chores

* **deps:** update docker/build-push-action action to v7.3.0 ([#2167](https://github.com/grafana/shared-workflows/issues/2167)) ([0148978](https://github.com/grafana/shared-workflows/commit/0148978cad395f466aea349566e5fca83f0a2e9d))
* **deps:** update docker/metadata-action action to v6.2.0 ([#2176](https://github.com/grafana/shared-workflows/issues/2176)) ([be284f2](https://github.com/grafana/shared-workflows/commit/be284f249b3191b688878dc5650d49285eb22dc1))
* **deps:** update docker/setup-buildx-action action to v4.2.0 ([#2177](https://github.com/grafana/shared-workflows/issues/2177)) ([9a77f1c](https://github.com/grafana/shared-workflows/commit/9a77f1cb3ac7b80c354c626541aae402de36681e))
* **deps:** update docker/setup-qemu-action action to v4.2.0 ([#2178](https://github.com/grafana/shared-workflows/issues/2178)) ([517b969](https://github.com/grafana/shared-workflows/commit/517b9699e0d5ab2797fb519976b72c12f7c3fcd7))
* **deps:** update grafana/shared-workflows/dockerhub-login action to v2.0.0 ([#2096](https://github.com/grafana/shared-workflows/issues/2096)) ([b9bd9af](https://github.com/grafana/shared-workflows/commit/b9bd9af9d088e4a7abca2fdc75b0ca10f7aae9de))
* **deps:** update grafana/shared-workflows/login-to-gar action to v1.0.3 ([#2091](https://github.com/grafana/shared-workflows/issues/2091)) ([80f6a4e](https://github.com/grafana/shared-workflows/commit/80f6a4efd0f3f38df47e42816a261e95fad0c4a8))

## [0.3.4](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.3.3...docker-build-push-image/v0.3.4) (2026-06-10)


### 🐛 Bug Fixes

* **create-github-app-token:** trigger release-please for reverted gatb change ([#1988](https://github.com/grafana/shared-workflows/issues/1988)) ([e6c8753](https://github.com/grafana/shared-workflows/commit/e6c875364b041be8288bcb1bee15f79cea31ffb1))
* remove shared-workflows checkout from composite actions ([#2036](https://github.com/grafana/shared-workflows/issues/2036)) ([d6624ff](https://github.com/grafana/shared-workflows/commit/d6624ff13ea9c78935851225fd1ccabb23423be6))


### 🔧 Miscellaneous Chores

* **deps:** update docker/build-push-action action to v7.2.0 ([#2018](https://github.com/grafana/shared-workflows/issues/2018)) ([647de49](https://github.com/grafana/shared-workflows/commit/647de495fb2403f2261b034a1b4610904cb38bf2))
* **deps:** update docker/metadata-action action to v6.1.0 ([#2021](https://github.com/grafana/shared-workflows/issues/2021)) ([ac9ad90](https://github.com/grafana/shared-workflows/commit/ac9ad908f81ccdceca9cb9f640c08a97e3073ba9))
* **deps:** update docker/setup-buildx-action action to v4.1.0 ([#2022](https://github.com/grafana/shared-workflows/issues/2022)) ([e942a3a](https://github.com/grafana/shared-workflows/commit/e942a3a5775e102da33db1bcb193cfddb3a47a26))
* **deps:** update docker/setup-qemu-action action to v4.1.0 ([#2023](https://github.com/grafana/shared-workflows/issues/2023)) ([4f49606](https://github.com/grafana/shared-workflows/commit/4f49606ee0350fdbbcbe95cd9a64486f89da32ae))

## [0.3.3](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.3.2...docker-build-push-image/v0.3.3) (2026-05-04)


### 🔧 Miscellaneous Chores

* **deps:** update docker/build-push-action action to v7.1.0 ([#1864](https://github.com/grafana/shared-workflows/issues/1864)) ([32404b4](https://github.com/grafana/shared-workflows/commit/32404b4f4a2a8ec646d6ee76ed3df0ab8f84bdfb))

## [0.3.2](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.3.1...docker-build-push-image/v0.3.2) (2026-03-19)


### 🔧 Miscellaneous Chores

* **deps:** update docker/build-push-action action to v7 ([#1785](https://github.com/grafana/shared-workflows/issues/1785)) ([490b672](https://github.com/grafana/shared-workflows/commit/490b6727050ad2740e5a8f86ac0e6c9e653fc15b))
* **deps:** update docker/metadata-action action to v6 ([#1787](https://github.com/grafana/shared-workflows/issues/1787)) ([de48747](https://github.com/grafana/shared-workflows/commit/de48747bf25be41fcb04d5d6ff05cc5eed0775fe))
* **deps:** update docker/setup-buildx-action action to v4 ([#1791](https://github.com/grafana/shared-workflows/issues/1791)) ([2376476](https://github.com/grafana/shared-workflows/commit/2376476a8678d5422711041823033659e4872548))
* **deps:** update docker/setup-qemu-action action to v4 ([#1792](https://github.com/grafana/shared-workflows/issues/1792)) ([a13ffd7](https://github.com/grafana/shared-workflows/commit/a13ffd766a74b4e4861aae33dc7fcfdecb5aad5a))

## [0.3.1](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.3.0...docker-build-push-image/v0.3.1) (2026-02-17)


### 📝 Documentation

* **docker-build-push-image:** clarify push input defaults ([#1719](https://github.com/grafana/shared-workflows/issues/1719)) ([256dfbb](https://github.com/grafana/shared-workflows/commit/256dfbbabfebc3e21d15113e9f5e876ba2fe7b48))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v6.0.2 ([#1672](https://github.com/grafana/shared-workflows/issues/1672)) ([3105e25](https://github.com/grafana/shared-workflows/commit/3105e251e687194e9b2b4b456cb2846a761e0df0))
* **deps:** update docker/build-push-action action to v6.19.0 ([#1717](https://github.com/grafana/shared-workflows/issues/1717)) ([37c176c](https://github.com/grafana/shared-workflows/commit/37c176c8a62d075692cbafeacbc4ea31613a33c5))
* **deps:** update docker/build-push-action action to v6.19.2 ([#1721](https://github.com/grafana/shared-workflows/issues/1721)) ([bf35378](https://github.com/grafana/shared-workflows/commit/bf35378348bf907badcc18ddf782201261c62d8c))
* **deps:** update docker/setup-buildx-action action to v3.12.0 ([#1633](https://github.com/grafana/shared-workflows/issues/1633)) ([9c7001f](https://github.com/grafana/shared-workflows/commit/9c7001fb8ab6048113c07b6454aea78589e0e6b9))

## [0.3.0](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.2.0...docker-build-push-image/v0.3.0) (2025-12-11)


### 🎉 Features

* **docker-build-push-image:** add builder input ([#1605](https://github.com/grafana/shared-workflows/issues/1605)) ([e39baa6](https://github.com/grafana/shared-workflows/commit/e39baa6584886aef49fe533215defc5627ffbd3f))


### 🐛 Bug Fixes

* **docker-build-push-image:** pass builder name to docker/build-push-action ([#1602](https://github.com/grafana/shared-workflows/issues/1602)) ([59bb68c](https://github.com/grafana/shared-workflows/commit/59bb68c6a0a1bc5701261915eaa04199916be716))


### 📝 Documentation

* **multiple:** add warning about push to GAR failure ([#1555](https://github.com/grafana/shared-workflows/issues/1555)) ([eb33f84](https://github.com/grafana/shared-workflows/commit/eb33f84481d38701f4d2c587a4817ce332784f5f))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v5.0.1 ([#1541](https://github.com/grafana/shared-workflows/issues/1541)) ([773f5b1](https://github.com/grafana/shared-workflows/commit/773f5b1eb7b717c5c89a2718c1c4322a45f2ed7f))
* **deps:** update actions/checkout action to v6 ([#1570](https://github.com/grafana/shared-workflows/issues/1570)) ([af4d9df](https://github.com/grafana/shared-workflows/commit/af4d9dfcfa9da2582544cd2a6e6dcf06e516f9ea))
* **deps:** update actions/checkout action to v6.0.1 ([#1590](https://github.com/grafana/shared-workflows/issues/1590)) ([2425a5f](https://github.com/grafana/shared-workflows/commit/2425a5fe46fb39d1d282caad59150165323e29a6))
* **deps:** update docker/metadata-action action to v5.10.0 ([#1582](https://github.com/grafana/shared-workflows/issues/1582)) ([d80ddba](https://github.com/grafana/shared-workflows/commit/d80ddba3b588ad911410ce91c599bbbe513196b0))
* **multiple:** deprecate old docker actions and add migration guide ([#1606](https://github.com/grafana/shared-workflows/issues/1606)) ([b6c252d](https://github.com/grafana/shared-workflows/commit/b6c252dc86cb65eaf2d8344d6d51ca07436214a2))

## [0.2.0](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.1.1...docker-build-push-image/v0.2.0) (2025-11-11)


### 🎉 Features

* **docker-build-push-image:** support annotations ([#1513](https://github.com/grafana/shared-workflows/issues/1513)) ([62333c1](https://github.com/grafana/shared-workflows/commit/62333c16b0e89cea15c9c4de726271fa4e638f96))


### 📝 Documentation

* improve docker build action docs ([#1486](https://github.com/grafana/shared-workflows/issues/1486)) ([2dd0b03](https://github.com/grafana/shared-workflows/commit/2dd0b0349e130ca5ccf86b3a61250589a840bdb2))


### 🔧 Miscellaneous Chores

* **deps:** update docker/metadata-action action to v5.9.0 ([#1501](https://github.com/grafana/shared-workflows/issues/1501)) ([2d5a067](https://github.com/grafana/shared-workflows/commit/2d5a0678eb32b0fd6655b4f7a3a7ec72eaf530ca))
* **deps:** update docker/setup-qemu-action action to v3.7.0 ([#1505](https://github.com/grafana/shared-workflows/issues/1505)) ([559f4cd](https://github.com/grafana/shared-workflows/commit/559f4cd66a01e0ebe256defa20964721f25bad1f))

## [0.1.1](https://github.com/grafana/shared-workflows/compare/docker-build-push-image/v0.1.0...docker-build-push-image/v0.1.1) (2025-11-07)


### 🐛 Bug Fixes

* **docker-build-push-image:** use labels from docker/metadata-action ([#1502](https://github.com/grafana/shared-workflows/issues/1502)) ([4d65325](https://github.com/grafana/shared-workflows/commit/4d65325ccd5a45fae20b0821f4ab15e2451d92ea))

## 0.1.0 (2025-10-15)


### 🎉 Features

* docker multi-arch composite actions ([#1347](https://github.com/grafana/shared-workflows/issues/1347)) ([3df0c01](https://github.com/grafana/shared-workflows/commit/3df0c015c8b528638bdbbccc6326b7c2edc79ae1))


### 🔧 Miscellaneous Chores

* **docker actions:** prep for releases ([#1404](https://github.com/grafana/shared-workflows/issues/1404)) ([b5b2517](https://github.com/grafana/shared-workflows/commit/b5b25178a74fbef4cc2db2252ac322729ab76e91))

## Changelog

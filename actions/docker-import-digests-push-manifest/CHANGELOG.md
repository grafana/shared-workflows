# Changelog

## [1.1.0](https://github.com/grafana/shared-workflows/compare/docker-import-digests-push-manifest/v1.0.0...docker-import-digests-push-manifest/v1.1.0) (2026-12-22)


### 🎉 Features

* **docker-build-push-image:** add Cloudsmith as a registry, with build provenance ([#2423](https://github.com/grafana/shared-workflows/issues/2423)) ([e8fdde1](https://github.com/grafana/shared-workflows/commit/e8fdde19db3daeb2cdc5c55c8c0a953db2927043))

## [1.0.0](https://github.com/grafana/shared-workflows/compare/docker-import-digests-push-manifest/v0.2.3...docker-import-digests-push-manifest/v1.0.0) (2026-11-03)


### ⚠ BREAKING CHANGES

* **docker-build-push-image:** remove Docker Hub support ([#2371](https://github.com/grafana/shared-workflows/issues/2371))

### 🎉 Features

* **docker-build-push-image:** remove Docker Hub support ([#2371](https://github.com/grafana/shared-workflows/issues/2371)) ([d60d8c5](https://github.com/grafana/shared-workflows/commit/d60d8c52b8ee47d4ecd78e7ee22e2050e8e44712))


### 🔧 Miscellaneous Chores

* **deps:** update actions/download-artifact action to v8.0.2 ([#2355](https://github.com/grafana/shared-workflows/issues/2355)) ([ff77b7d](https://github.com/grafana/shared-workflows/commit/ff77b7d668a03745a3a334efc9c8e4a126c3b4c1))

## [0.2.3](https://github.com/grafana/shared-workflows/compare/docker-import-digests-push-manifest/v0.2.2...docker-import-digests-push-manifest/v0.2.3) (2026-10-08)


### 🐛 Bug Fixes

* **multiple:** bump login-to-gar to v1.0.4 for login retries ([#2339](https://github.com/grafana/shared-workflows/issues/2339)) ([adfaf42](https://github.com/grafana/shared-workflows/commit/adfaf42c5d203fa57f27e9d69133efdf98a28f8a))


### 📝 Documentation

* generate action and workflow input/output tables ([#2276](https://github.com/grafana/shared-workflows/issues/2276)) ([ddcc1f8](https://github.com/grafana/shared-workflows/commit/ddcc1f84239514abefa7b02481bfcc24bd88c4ca))


### 🔧 Miscellaneous Chores

* **deps:** update actions/setup-go action to v6.5.0 ([#2145](https://github.com/grafana/shared-workflows/issues/2145)) ([67f1fea](https://github.com/grafana/shared-workflows/commit/67f1fea99eb1c85cc97bb621d3b3130381f623a9))
* **deps:** update actions/setup-go action to v7 ([#2233](https://github.com/grafana/shared-workflows/issues/2233)) ([80e1047](https://github.com/grafana/shared-workflows/commit/80e1047e842e97d3cf0dc01269955fbede9b8932))
* **deps:** update docker/metadata-action action to v6.2.0 ([#2176](https://github.com/grafana/shared-workflows/issues/2176)) ([be284f2](https://github.com/grafana/shared-workflows/commit/be284f249b3191b688878dc5650d49285eb22dc1))
* **deps:** update docker/setup-buildx-action action to v4.2.0 ([#2177](https://github.com/grafana/shared-workflows/issues/2177)) ([9a77f1c](https://github.com/grafana/shared-workflows/commit/9a77f1cb3ac7b80c354c626541aae402de36681e))
* **deps:** update grafana/shared-workflows/dockerhub-login action to v2.0.0 ([#2096](https://github.com/grafana/shared-workflows/issues/2096)) ([b9bd9af](https://github.com/grafana/shared-workflows/commit/b9bd9af9d088e4a7abca2fdc75b0ca10f7aae9de))
* **deps:** update grafana/shared-workflows/login-to-gar action to v1.0.3 ([#2091](https://github.com/grafana/shared-workflows/issues/2091)) ([80f6a4e](https://github.com/grafana/shared-workflows/commit/80f6a4efd0f3f38df47e42816a261e95fad0c4a8))

## [0.2.2](https://github.com/grafana/shared-workflows/compare/docker-import-digests-push-manifest/v0.2.1...docker-import-digests-push-manifest/v0.2.2) (2026-06-10)


### 🐛 Bug Fixes

* **create-github-app-token:** trigger release-please for reverted gatb change ([#1988](https://github.com/grafana/shared-workflows/issues/1988)) ([e6c8753](https://github.com/grafana/shared-workflows/commit/e6c875364b041be8288bcb1bee15f79cea31ffb1))
* remove shared-workflows checkout from composite actions ([#2036](https://github.com/grafana/shared-workflows/issues/2036)) ([d6624ff](https://github.com/grafana/shared-workflows/commit/d6624ff13ea9c78935851225fd1ccabb23423be6))


### 🔧 Miscellaneous Chores

* **deps:** update docker/metadata-action action to v6.1.0 ([#2021](https://github.com/grafana/shared-workflows/issues/2021)) ([ac9ad90](https://github.com/grafana/shared-workflows/commit/ac9ad908f81ccdceca9cb9f640c08a97e3073ba9))
* **deps:** update docker/setup-buildx-action action to v4.1.0 ([#2022](https://github.com/grafana/shared-workflows/issues/2022)) ([e942a3a](https://github.com/grafana/shared-workflows/commit/e942a3a5775e102da33db1bcb193cfddb3a47a26))

## [0.2.1](https://github.com/grafana/shared-workflows/compare/docker-import-digests-push-manifest/v0.2.0...docker-import-digests-push-manifest/v0.2.1) (2026-05-04)


### 🔧 Miscellaneous Chores

* **deps:** update actions/download-artifact action to v8 ([#1749](https://github.com/grafana/shared-workflows/issues/1749)) ([9169dac](https://github.com/grafana/shared-workflows/commit/9169dac82ee307312a1c948918184ea02f34aff8))
* **deps:** update actions/download-artifact action to v8.0.1 ([#1803](https://github.com/grafana/shared-workflows/issues/1803)) ([1fa2a72](https://github.com/grafana/shared-workflows/commit/1fa2a7215acb603ae344a91da488771e1b11502b))
* **deps:** update actions/setup-go action to v6.3.0 ([#1756](https://github.com/grafana/shared-workflows/issues/1756)) ([c6b0752](https://github.com/grafana/shared-workflows/commit/c6b07529443393154d824d1ad0e707f4b3d090f6))
* **deps:** update actions/setup-go action to v6.4.0 ([#1837](https://github.com/grafana/shared-workflows/issues/1837)) ([170bd5b](https://github.com/grafana/shared-workflows/commit/170bd5b0ba3c2414519216fd5d7f0fe5a40e3f40))
* **deps:** update docker/metadata-action action to v6 ([#1787](https://github.com/grafana/shared-workflows/issues/1787)) ([de48747](https://github.com/grafana/shared-workflows/commit/de48747bf25be41fcb04d5d6ff05cc5eed0775fe))
* **deps:** update docker/setup-buildx-action action to v4 ([#1791](https://github.com/grafana/shared-workflows/issues/1791)) ([2376476](https://github.com/grafana/shared-workflows/commit/2376476a8678d5422711041823033659e4872548))

## [0.2.0](https://github.com/grafana/shared-workflows/compare/docker-import-digests-push-manifest/v0.1.1...docker-import-digests-push-manifest/v0.2.0) (2026-02-25)


### 🎉 Features

* **docker-import-digests-push-manifest:** add manifest detail outputs ([f5bed00](https://github.com/grafana/shared-workflows/commit/f5bed0079a15c2c2ebfec1a76fc3b8e646f7f892))
* **docker-import-digests-push-manifest:** add manifest summaries ([#1745](https://github.com/grafana/shared-workflows/issues/1745)) ([f5bed00](https://github.com/grafana/shared-workflows/commit/f5bed0079a15c2c2ebfec1a76fc3b8e646f7f892))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v5.0.1 ([#1541](https://github.com/grafana/shared-workflows/issues/1541)) ([773f5b1](https://github.com/grafana/shared-workflows/commit/773f5b1eb7b717c5c89a2718c1c4322a45f2ed7f))
* **deps:** update actions/checkout action to v6 ([#1570](https://github.com/grafana/shared-workflows/issues/1570)) ([af4d9df](https://github.com/grafana/shared-workflows/commit/af4d9dfcfa9da2582544cd2a6e6dcf06e516f9ea))
* **deps:** update actions/checkout action to v6.0.1 ([#1590](https://github.com/grafana/shared-workflows/issues/1590)) ([2425a5f](https://github.com/grafana/shared-workflows/commit/2425a5fe46fb39d1d282caad59150165323e29a6))
* **deps:** update actions/checkout action to v6.0.2 ([#1672](https://github.com/grafana/shared-workflows/issues/1672)) ([3105e25](https://github.com/grafana/shared-workflows/commit/3105e251e687194e9b2b4b456cb2846a761e0df0))
* **deps:** update actions/setup-go action to v6.2.0 ([#1746](https://github.com/grafana/shared-workflows/issues/1746)) ([9be2f51](https://github.com/grafana/shared-workflows/commit/9be2f51d865bc51202190c8ca09c0382c9a2f7fa))
* **deps:** update docker/metadata-action action to v5.10.0 ([#1582](https://github.com/grafana/shared-workflows/issues/1582)) ([d80ddba](https://github.com/grafana/shared-workflows/commit/d80ddba3b588ad911410ce91c599bbbe513196b0))
* **deps:** update docker/setup-buildx-action action to v3.12.0 ([#1633](https://github.com/grafana/shared-workflows/issues/1633)) ([9c7001f](https://github.com/grafana/shared-workflows/commit/9c7001fb8ab6048113c07b6454aea78589e0e6b9))
* **deps:** update github artifact actions ([3b65def](https://github.com/grafana/shared-workflows/commit/3b65def88604a4f3789b144e891b14efeb528057))
* **deps:** update github artifact actions (major) ([#1629](https://github.com/grafana/shared-workflows/issues/1629)) ([3b65def](https://github.com/grafana/shared-workflows/commit/3b65def88604a4f3789b144e891b14efeb528057))

## [0.1.1](https://github.com/grafana/shared-workflows/compare/docker-import-digests-push-manifest/v0.1.0...docker-import-digests-push-manifest/v0.1.1) (2025-11-12)


### 🔧 Miscellaneous Chores

* **deps:** update docker/metadata-action action to v5.9.0 ([#1501](https://github.com/grafana/shared-workflows/issues/1501)) ([2d5a067](https://github.com/grafana/shared-workflows/commit/2d5a0678eb32b0fd6655b4f7a3a7ec72eaf530ca))
* **deps:** update github artifact actions ([ebaf11d](https://github.com/grafana/shared-workflows/commit/ebaf11d9a28ba8617d6c1db41ca7ecb97005e4b4))
* **deps:** update github artifact actions (major) ([#1463](https://github.com/grafana/shared-workflows/issues/1463)) ([ebaf11d](https://github.com/grafana/shared-workflows/commit/ebaf11d9a28ba8617d6c1db41ca7ecb97005e4b4))

## 0.1.0 (2025-10-15)


### 🎉 Features

* docker multi-arch composite actions ([#1347](https://github.com/grafana/shared-workflows/issues/1347)) ([3df0c01](https://github.com/grafana/shared-workflows/commit/3df0c015c8b528638bdbbccc6326b7c2edc79ae1))


### 🔧 Miscellaneous Chores

* **docker actions:** prep for releases ([#1404](https://github.com/grafana/shared-workflows/issues/1404)) ([b5b2517](https://github.com/grafana/shared-workflows/commit/b5b25178a74fbef4cc2db2252ac322729ab76e91))
* **docker-import-digests-push-manifest:** remove unused input ([#1405](https://github.com/grafana/shared-workflows/issues/1405)) ([18ca254](https://github.com/grafana/shared-workflows/commit/18ca2547c35880bf66e1b0f7288f8b3d7adb41ce))

## Changelog

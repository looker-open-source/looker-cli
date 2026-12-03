# Changelog

## [1.4.0](https://github.com/looker-open-source/looker-cli/compare/v1.3.0...v1.4.0) (2026-12-03)


### Features

* **cmd:** add --exclude subfolder filter to folder export ([#345](https://github.com/looker-open-source/looker-cli/issues/345)) ([5913b83](https://github.com/looker-open-source/looker-cli/commit/5913b83837f43984081f4da6f4778d8602e51b6c)), closes [#267](https://github.com/looker-open-source/looker-cli/issues/267)


### Bug Fixes

* bind imported merged-results tiles to their merge query's result maker ([#347](https://github.com/looker-open-source/looker-cli/issues/347)) ([b8a506b](https://github.com/looker-open-source/looker-cli/commit/b8a506bea2d31bbf3e5f90d544f1fdf5bb3b4292)), closes [#342](https://github.com/looker-open-source/looker-cli/issues/342)
* handle --su --text tokens, --host profile scoping, and export output paths ([#354](https://github.com/looker-open-source/looker-cli/issues/354)) ([9624bff](https://github.com/looker-open-source/looker-cli/commit/9624bff449477a0343ffce53acacfe9f4f8fbd08))

## [1.3.0](https://github.com/looker-open-source/looker-cli/compare/v1.2.1...v1.3.0) (2026-11-12)


### Features

* update to 26.24 api and sdk ([#343](https://github.com/looker-open-source/looker-cli/issues/343)) ([ac2f6fd](https://github.com/looker-open-source/looker-cli/commit/ac2f6fd9f9ed669f9ddc927c74311fd6dc59606e))

## [1.2.1](https://github.com/looker-open-source/looker-cli/compare/v1.2.0...v1.2.1) (2026-10-30)


### Bug Fixes

* **auth:** atomic locked credential storage and Windows token-file support ([#337](https://github.com/looker-open-source/looker-cli/issues/337)) ([1ce7171](https://github.com/looker-open-source/looker-cli/commit/1ce717157fecb1d035641e58bf38253682a995e2))
* **client,cmd:** wire timeout/proxy/verify-ssl, harden OAuth state, and drop dead --force ([#339](https://github.com/looker-open-source/looker-cli/issues/339)) ([0272e06](https://github.com/looker-open-source/looker-cli/commit/0272e0607847e0b2a119ee422abddd67aa7f47d8))
* **cmd:** check write/update errors, separate stderr, and fail on partial errors ([#338](https://github.com/looker-open-source/looker-cli/issues/338)) ([85f4c91](https://github.com/looker-open-source/looker-cli/commit/85f4c91001d4c271314ef2e2d4942a485fdaca43))
* **cmd:** fix project URL encoding, attribute panics/overwrites, user export ID, and role member removal ([#336](https://github.com/looker-open-source/looker-cli/issues/336)) ([eab0053](https://github.com/looker-open-source/looker-cli/commit/eab0053516eba06d8d8a26db351937a833afb23f))
* **cmd:** prevent double-encoding path params and preserve base URL path in api commands ([#340](https://github.com/looker-open-source/looker-cli/issues/340)) ([6eee3f3](https://github.com/looker-open-source/looker-cli/commit/6eee3f336562d8488c83209e527f7ce7c5827b3f))
* prevent su bypass, debug credential leak, and data loss in mv/import --force ([#333](https://github.com/looker-open-source/looker-cli/issues/333)) ([4d78c97](https://github.com/looker-open-source/looker-cli/commit/4d78c97acb9fd3eca916f524aeca16f8e9dafda1))

## [1.2.0](https://github.com/looker-open-source/looker-cli/compare/v1.1.1...v1.2.0) (2026-10-27)


### Features

* Update to 26.22 api and sdk ([#331](https://github.com/looker-open-source/looker-cli/issues/331)) ([803cd51](https://github.com/looker-open-source/looker-cli/commit/803cd511d05ffc9bdb78bba0288b55aff0f0de10))


### Bug Fixes

* enrich dashboard export with looks and link look-backed elements on import ([#330](https://github.com/looker-open-source/looker-cli/issues/330)) ([f56682d](https://github.com/looker-open-source/looker-cli/commit/f56682d29dbc360646fac19fe0cfc156829a0483))

## [1.1.1](https://github.com/looker-open-source/looker-cli/compare/v1.1.0...v1.1.1) (2026-10-22)


### Bug Fixes

* place imported dashboard elements on their original tab ([#322](https://github.com/looker-open-source/looker-cli/issues/322)) ([#324](https://github.com/looker-open-source/looker-cli/issues/324)) ([0d2069f](https://github.com/looker-open-source/looker-cli/commit/0d2069fdf2c8788f8ad5246797ea757140f81fc6))
* preserve classic dashboard style on export and import ([#323](https://github.com/looker-open-source/looker-cli/issues/323)) ([#325](https://github.com/looker-open-source/looker-cli/issues/325)) ([24fabff](https://github.com/looker-open-source/looker-cli/commit/24fabff1b6c21f8151ac5abf877933cf9c79b9cd))

## [1.1.0](https://github.com/looker-open-source/looker-cli/compare/v1.0.0...v1.1.0) (2026-10-17)


### Features

* project commit and project push ([#303](https://github.com/looker-open-source/looker-cli/issues/303)) ([160fa24](https://github.com/looker-open-source/looker-cli/commit/160fa24ab182d81d522029411102c4bc59e03344))


### Bug Fixes

* strip scheme and trailing slash from hostnames ([#321](https://github.com/looker-open-source/looker-cli/issues/321)) ([8df93c3](https://github.com/looker-open-source/looker-cli/commit/8df93c376818345e01bf58971ed3e16335122b1d))

## [1.0.0](https://github.com/looker-open-source/looker-cli/compare/v0.4.11...v1.0.0) (2026-10-13)


### Features

* Update to 26.20 api and sdk ([#318](https://github.com/looker-open-source/looker-cli/issues/318)) ([2562fd8](https://github.com/looker-open-source/looker-cli/commit/2562fd88b949b2f94fbbe0889e1038e1c37b4967))

## [0.4.11](https://github.com/looker-open-source/looker-cli/compare/v0.4.10...v0.4.11) (2026-10-07)


### Bug Fixes

* handle dashboard elements with query inside result_maker ([#305](https://github.com/looker-open-source/looker-cli/issues/305)) ([#316](https://github.com/looker-open-source/looker-cli/issues/316)) ([4e5a660](https://github.com/looker-open-source/looker-cli/commit/4e5a6600e765b4810988524a5d2f84b520f06c66))
* handle slug conflicts and strip read-only fields when overwriting dashboards ([#306](https://github.com/looker-open-source/looker-cli/issues/306)) ([#315](https://github.com/looker-open-source/looker-cli/issues/315)) ([5474086](https://github.com/looker-open-source/looker-cli/commit/5474086c03d5c0dd13414c73a4abd871624e36b3))

## [0.4.10](https://github.com/looker-open-source/looker-cli/compare/v0.4.9...v0.4.10) (2026-10-06)


### Features

* updated to Looker SDK 26.18 ([#313](https://github.com/looker-open-source/looker-cli/issues/313)) ([a2ae880](https://github.com/looker-open-source/looker-cli/commit/a2ae880ea6e851040868f6d9691ada51c4dd0fb4))

## [0.4.9](https://github.com/looker-open-source/looker-cli/compare/v0.4.8...v0.4.9) (2026-10-02)


### Features

* add support to pass custom headers in api requests ([#312](https://github.com/looker-open-source/looker-cli/issues/312)) ([1284c6a](https://github.com/looker-open-source/looker-cli/commit/1284c6a5490724c1e1274e0ea7620378f8c93911))
* support for 26.18 api ([#310](https://github.com/looker-open-source/looker-cli/issues/310)) ([3051528](https://github.com/looker-open-source/looker-cli/commit/30515284f469819bd3c07406e1d87f308cef2a75))


### Bug Fixes

* delete tokens on logout or after expiration ([#308](https://github.com/looker-open-source/looker-cli/issues/308)) ([8095d53](https://github.com/looker-open-source/looker-cli/commit/8095d53ae50f4b85132a1d467879ae291daf72d5))

## [0.4.8](https://github.com/looker-open-source/looker-cli/compare/v0.4.7...v0.4.8) (2026-07-14)


### Features

* update to 26.12 api ([#301](https://github.com/looker-open-source/looker-cli/issues/301)) ([6171b07](https://github.com/looker-open-source/looker-cli/commit/6171b078ea8e327870f9512fd3c6c46873684066))

## [0.4.7](https://github.com/looker-open-source/looker-cli/compare/v0.4.6...v0.4.7) (2026-06-26)


### Bug Fixes

* track ssl flag in profile ([#298](https://github.com/looker-open-source/looker-cli/issues/298)) ([443385b](https://github.com/looker-open-source/looker-cli/commit/443385bd1a283a13770af802588226aabc6eec14))

## [0.4.6](https://github.com/looker-open-source/looker-cli/compare/v0.4.5...v0.4.6) (2026-06-25)


### Bug Fixes

* fixed dashboard cat and dashboard import to handle merge results properly ([#295](https://github.com/looker-open-source/looker-cli/issues/295)) ([d840385](https://github.com/looker-open-source/looker-cli/commit/d840385f6a618f19f6dd5906d9a73d9a638115e8))

## [0.4.5](https://github.com/looker-open-source/looker-cli/compare/v0.4.4...v0.4.5) (2026-06-16)


### Bug Fixes

* fix handling of table calcs and filters on dashboard import ([7501ceb](https://github.com/looker-open-source/looker-cli/commit/7501cebe2efb3ba0e9a9ae8bbe42de35f9997bf0))

## [0.4.4](https://github.com/looker-open-source/looker-cli/compare/v0.4.3...v0.4.4) (2026-06-15)


### Bug Fixes

* switch to block annotation markers for release-please ([24b7dc0](https://github.com/looker-open-source/looker-cli/commit/24b7dc048fb306654e3447f7e2fae262afde3593))
* update extra-files configuration to specify generic updater type ([f684ae6](https://github.com/looker-open-source/looker-cli/commit/f684ae65c942bd3ae922c389a0e3c93d8df9a6c8))

## [0.4.3](https://github.com/looker-open-source/looker-cli/compare/v0.4.2...v0.4.3) (2026-06-15)


### Bug Fixes

* More fixes for dashboard import ([#287](https://github.com/looker-open-source/looker-cli/issues/287)) ([9f731f1](https://github.com/looker-open-source/looker-cli/commit/9f731f1b0eea0f4735ed5e75d8437aea9c476d54))

## [0.4.2](https://github.com/looker-open-source/looker-cli/compare/v0.4.1...v0.4.2) (2026-06-15)


### Bug Fixes

* correct archive format fields in GoReleaser config ([6b0cbca](https://github.com/looker-open-source/looker-cli/commit/6b0cbca97b692d185f5d5bc1729a4bea8d81a955))

## [0.4.1](https://github.com/looker-open-source/looker-cli/compare/v0.4.0...v0.4.1) (2026-06-15)


### Bug Fixes

* Dashboard import works properly ([#285](https://github.com/looker-open-source/looker-cli/issues/285)) ([f47cbd8](https://github.com/looker-open-source/looker-cli/commit/f47cbd839d7b402fb779dbc95fe10036452aff42))
* release zip archives for windows ([#282](https://github.com/looker-open-source/looker-cli/issues/282)) ([0981942](https://github.com/looker-open-source/looker-cli/commit/09819429597f74a7d734bf1a2e630985548ade40))
* update release-please config to use extra-files for Go ([#284](https://github.com/looker-open-source/looker-cli/issues/284)) ([79e6a75](https://github.com/looker-open-source/looker-cli/commit/79e6a75680934e3480cd583e07e750c29f025dee))

## [0.4.0](https://github.com/looker-open-source/gzr/compare/v0.3.19...v0.4.0) (2026-06-15)


### Features

* Rewrite in Go plus full api coverage and OAuth support ([#281](https://github.com/looker-open-source/gzr/issues/281)) ([fe2ebda](https://github.com/looker-open-source/gzr/commit/fe2ebda30f1ecaa1b89d79520b3cea20be4cf457))


### Bug Fixes

* fix release please settings ([#280](https://github.com/looker-open-source/gzr/issues/280)) ([ff53d8c](https://github.com/looker-open-source/gzr/commit/ff53d8c1f503a975ac8b1f88ef85469c8cfc77ae))
* handle-missing-versions-endpoint-in-api-call ([#270](https://github.com/looker-open-source/gzr/issues/270)) ([6b146b3](https://github.com/looker-open-source/gzr/commit/6b146b30c7acb4e3ccbe74537cfc8f9fa19a0f0e))

## [0.3.19](https://github.com/looker-open-source/gzr/compare/v0.3.18...v0.3.19) (2026-03-30)


### Bug Fixes

* Refactored dashboard import to properly work with tabbed dashboards ([#274](https://github.com/looker-open-source/gzr/issues/274)) ([3a8edb3](https://github.com/looker-open-source/gzr/commit/3a8edb321a7cf8dd46859d55669236e76351f18d))

## [0.3.18](https://github.com/looker-open-source/gzr/compare/v0.3.17...v0.3.18) (2024-08-06)


### Bug Fixes

* send wanring and error text to  instead of ([0ba321c](https://github.com/looker-open-source/gzr/commit/0ba321cfce3e9e2021b7ffaf458d87961667caaa))

## [0.3.17](https://github.com/looker-open-source/gzr/compare/v0.3.16...v0.3.17) (2024-07-19)


### Bug Fixes

* continue after 403 error on dashboard cat getting alerts if user is not admin ([5074ec3](https://github.com/looker-open-source/gzr/commit/5074ec3ddc0d1278693fdec5b42d88602bb3ee46))

## [0.3.16](https://github.com/looker-open-source/gzr/compare/v0.3.15...v0.3.16) (2024-06-27)


### Features

* randomize a specific alert by alert_id ([0e9cf40](https://github.com/looker-open-source/gzr/commit/0e9cf401346845d4f740a75379161cecddf1669b))
* randomize a specific plan by plan_id ([99d30f1](https://github.com/looker-open-source/gzr/commit/99d30f1747eafa81989bfd3bfc728c5a367fc1e3))

## [0.3.15](https://github.com/looker-open-source/gzr/compare/v0.3.14...v0.3.15) (2024-06-12)


### Features

* Alert randomization ([f367d8e](https://github.com/looker-open-source/gzr/commit/f367d8e5e0d164cf5cf1d9b7e79ed93fd2c0ea62))
* Plan randomization ([3176fe0](https://github.com/looker-open-source/gzr/commit/3176fe0032c237adcb7b95d821e0f54323e19221))

## [0.3.14](https://github.com/looker-open-source/gzr/compare/v0.3.13...v0.3.14) (2024-03-11)


### Bug Fixes

* typo NotFoud error ([f391d43](https://github.com/looker-open-source/gzr/commit/f391d43dc75f4a06f89cb13b7c4200d870d77b49))

## [0.3.13](https://github.com/looker-open-source/gzr/compare/v0.3.12...v0.3.13) (2024-02-20)


### Bug Fixes

* clean up eval code ([b478a45](https://github.com/looker-open-source/gzr/commit/b478a45327ddf1e48441e780c54ad280822d736c))
* remove eval from lib/gzr/commands/alert/ls.rb ([5a3e53a](https://github.com/looker-open-source/gzr/commit/5a3e53a528b9f05ff86716980f435c0225ecb6b5))
* remove eval from lib/gzr/commands/alert/notifications.rb ([1a06c3c](https://github.com/looker-open-source/gzr/commit/1a06c3ca9541e049f93ae9bb5eccb31d639437fa))
* remove eval from lib/gzr/commands/attribute/ls.rb ([5bc8051](https://github.com/looker-open-source/gzr/commit/5bc80514d88bfb344d90f1a736521354774c63f2))
* remove eval from lib/gzr/commands/connection/dialects.rb ([1a45294](https://github.com/looker-open-source/gzr/commit/1a45294a4e97f714c7d523d8bf6e8a01c5341380))
* remove eval from lib/gzr/commands/connection/ls.rb ([87e36f8](https://github.com/looker-open-source/gzr/commit/87e36f8223f9585938b9c33d06b18055f2f78de2))
* remove eval from lib/gzr/commands/connection/test.rb ([70f1e27](https://github.com/looker-open-source/gzr/commit/70f1e274cad6fa2506d07afb24f54ca6474e89de))
* remove eval from lib/gzr/commands/folder/top.rb ([42740d2](https://github.com/looker-open-source/gzr/commit/42740d23a4771ffb98e732322882104960dc5949))
* remove eval from lib/gzr/commands/group/ls.rb ([21e0169](https://github.com/looker-open-source/gzr/commit/21e016960f6c3e30885c830817a84c351c0e77c4))
* remove eval from lib/gzr/commands/group/member_groups.rb ([e4b20b3](https://github.com/looker-open-source/gzr/commit/e4b20b37a8935efd21a654ed88653f96ba87c446))
* remove eval from lib/gzr/commands/group/member_users.rb ([956ac4e](https://github.com/looker-open-source/gzr/commit/956ac4eb967266f9829a80f4f21d6b0cc9442577))
* remove eval from lib/gzr/commands/model/ls.rb ([8d23a68](https://github.com/looker-open-source/gzr/commit/8d23a687cc23fe4827ab6597054f6420a954513d))
* remove eval from lib/gzr/commands/model/set/ls.rb ([596f60a](https://github.com/looker-open-source/gzr/commit/596f60aaac0570874771aee5e12cdcb746a0fd8b))
* remove eval from lib/gzr/commands/permission/ls.rb ([b79897b](https://github.com/looker-open-source/gzr/commit/b79897b1915a9fb7dd265b27ba7c507af07dc620))
* remove eval from lib/gzr/commands/permission/set/ls.rb ([f47916d](https://github.com/looker-open-source/gzr/commit/f47916d396d8c01484d7d24f183b342736282f7f))
* remove eval from lib/gzr/commands/plan/failures.rb ([b912249](https://github.com/looker-open-source/gzr/commit/b9122494ff2f4dd2d9d5294df6f0900d5fd60983))
* remove eval from lib/gzr/commands/plan/ls.rb ([84e74f4](https://github.com/looker-open-source/gzr/commit/84e74f439f327fb8e4faa74dcc6d166a016573b2))
* remove eval from lib/gzr/commands/project/branch.rb ([2b36a27](https://github.com/looker-open-source/gzr/commit/2b36a2757e9edd0e7305ecc8dea2ff6ba01fc5c8))
* remove eval from lib/gzr/commands/project/ls.rb ([70e80d6](https://github.com/looker-open-source/gzr/commit/70e80d6253ced09fd9ec96918f8eed90f5f1d4c6))
* remove eval from lib/gzr/commands/role/group_ls.rb ([43dd2ec](https://github.com/looker-open-source/gzr/commit/43dd2eca15211bcf0032b006de71a9b85a225ba9))
* remove eval from lib/gzr/commands/role/ls.rb ([fae96e7](https://github.com/looker-open-source/gzr/commit/fae96e7c99fdd27d3bd141ae334eaa8cf6ba572b))
* remove eval from lib/gzr/commands/role/user_ls.rb ([6a53980](https://github.com/looker-open-source/gzr/commit/6a53980eb7a407bce9d163b6fb6264c03c64b623))
* remove eval from lib/gzr/commands/user/me.rb ([af070e3](https://github.com/looker-open-source/gzr/commit/af070e3b8f7aa4acbc11e3665b94a203c3a1962e))
* use query_slug in merge query api ([beb1524](https://github.com/looker-open-source/gzr/commit/beb152409d43032d45299cf4687031254d27872c))

## [0.3.12](https://github.com/looker-open-source/gzr/compare/v0.3.11...v0.3.12) (2023-10-04)


### Bug Fixes

* called row element with wrong method ([e1b7bf7](https://github.com/looker-open-source/gzr/commit/e1b7bf7e0f0873dd4655ae8cd01d25d2ca978db2))

## [0.3.11](https://github.com/looker-open-source/gzr/compare/v0.3.10...v0.3.11) (2023-09-29)


### Features

* Tech debt removal for better testing ([#223](https://github.com/looker-open-source/gzr/issues/223)) ([e3a7e88](https://github.com/looker-open-source/gzr/commit/e3a7e889fe020a4a1a5f496b634b11cf96c3028f))

## [0.3.10](https://github.com/looker-open-source/gzr/compare/v0.3.9...v0.3.10) (2023-06-28)


### Bug Fixes

* Faraday 2.x ([bdc5e52](https://github.com/looker-open-source/gzr/commit/bdc5e5205c1be21d76b93624f193fadb8a1b32b3))

## [0.3.9](https://github.com/looker-open-source/gzr/compare/v0.3.8...v0.3.9) (2023-05-25)


### Bug Fixes

* model import handles case where model already exists ([302b4db](https://github.com/looker-open-source/gzr/commit/302b4db60ecf0a3b5fc92c34f1fd36f9afaf8f40))

## [0.3.8](https://github.com/looker-open-source/gzr/compare/v0.3.7...v0.3.8) (2023-05-16)


### Features

* create role command ([#204](https://github.com/looker-open-source/gzr/issues/204)) ([cba4a80](https://github.com/looker-open-source/gzr/commit/cba4a803af8298915ca0e2189919d542bfd9f982))
* management of model sets ([#200](https://github.com/looker-open-source/gzr/issues/200)) ([1b964ca](https://github.com/looker-open-source/gzr/commit/1b964ca25cf7eb55ff211dab6ae48c174ad3f4b6))
* Permission Set management ([#203](https://github.com/looker-open-source/gzr/issues/203)) ([ef7355c](https://github.com/looker-open-source/gzr/commit/ef7355c41234928996540f2c6ed50ba358e197b7))
* show available permissions in tree format ([#202](https://github.com/looker-open-source/gzr/issues/202)) ([c702a64](https://github.com/looker-open-source/gzr/commit/c702a64a5247fb151b155d1c6d1116cb20cccc0f))

## [0.3.7](https://github.com/looker-open-source/gzr/compare/v0.3.6...v0.3.7) (2023-05-10)


### Features

* option to sync lookml dashboard on import_lookml if it exists already ([#196](https://github.com/looker-open-source/gzr/issues/196)) ([c8ec619](https://github.com/looker-open-source/gzr/commit/c8ec619186c6a0ce81633d701f78444f4e488a5b))


### Bug Fixes

* Update connection calling wrong API method ([#197](https://github.com/looker-open-source/gzr/issues/197)) ([e122b47](https://github.com/looker-open-source/gzr/commit/e122b47fca9f2ff218cff0904c147cf94d54fe69))

## [0.3.6](https://github.com/looker-open-source/gzr/compare/v0.3.5...v0.3.6) (2023-05-09)


### Features

* dashboard sync_lookml to sync UDDs with their associated lookml dashboards ([#194](https://github.com/looker-open-source/gzr/issues/194)) ([7b94a79](https://github.com/looker-open-source/gzr/commit/7b94a7962d36d865759b105b481f602aac87523e))

## [0.3.5](https://github.com/looker-open-source/gzr/compare/v0.3.4...v0.3.5) (2023-05-05)


### Features

* dashboard import_lookml ([#192](https://github.com/looker-open-source/gzr/issues/192)) ([248d5eb](https://github.com/looker-open-source/gzr/commit/248d5eb4b9e1c9ae302ab1b598784dd5065e9bf0))

## [0.3.4](https://github.com/looker-open-source/gzr/compare/v0.3.3...v0.3.4) (2023-05-04)


### Features

* More project and model commands ([#190](https://github.com/looker-open-source/gzr/issues/190)) ([2d05d00](https://github.com/looker-open-source/gzr/commit/2d05d00a13721fdde733aecb6c99985ee5a1b081))

## [0.3.3](https://github.com/looker-open-source/gzr/compare/v0.3.2...v0.3.3) (2023-05-02)


### Features

* Connection handling with Gazer ([#184](https://github.com/looker-open-source/gzr/issues/184)) ([346c9b7](https://github.com/looker-open-source/gzr/commit/346c9b7ea846acd604dbe929fab71e2ae0a5cf71))
* get and create deplpy keys for git. ([7b4a9e2](https://github.com/looker-open-source/gzr/commit/7b4a9e225596f54b6ec58d4923ac9e3d73106bd6))
* import and update a project ([#186](https://github.com/looker-open-source/gzr/issues/186)) ([825ab29](https://github.com/looker-open-source/gzr/commit/825ab297e99b4c09721bda3c72fce969fd16c5e8))
* Persistent tokens for login ([#182](https://github.com/looker-open-source/gzr/issues/182)) ([482c00f](https://github.com/looker-open-source/gzr/commit/482c00f4cb40519a3d3e7aac771e3b52c553e5d1))
* Project management and session management additions ([#185](https://github.com/looker-open-source/gzr/issues/185)) ([0093a60](https://github.com/looker-open-source/gzr/commit/0093a6057bd953773939fdf901631bab0e9109c6))


### Bug Fixes

* wrong method called in project update ([165630d](https://github.com/looker-open-source/gzr/commit/165630d3dabbe2947a22a439e54f6692d21e013a))

## [0.3.2](https://github.com/looker-open-source/gzr/compare/v0.3.1...v0.3.2) (2023-04-21)


### Features

* Alerts management through gazer ([#180](https://github.com/looker-open-source/gzr/issues/180)) ([74d0307](https://github.com/looker-open-source/gzr/commit/74d0307d63602df5efad98e7c8e92b91740a4afc))

## [0.3.1](https://github.com/looker-open-source/gzr/compare/v0.3.0...v0.3.1) (2023-04-20)


### Features

* Add --trim option for dashboard cat, look cat, and folder export commands ([#178](https://github.com/looker-open-source/gzr/issues/178)) ([3173796](https://github.com/looker-open-source/gzr/commit/317379600803cfb92d223980930c0831fe8c247d))

## [0.3.0](https://github.com/looker-open-source/gzr/compare/v0.2.60...v0.3.0) (2023-04-13)


### Features

* Misc fixes ([#175](https://github.com/looker-open-source/gzr/issues/175)) ([20b334b](https://github.com/looker-open-source/gzr/commit/20b334b3e4d1a76ecef79d5c686f6cf428cdc47d))


### Miscellaneous Chores

* release 0.3.0 ([5ed2182](https://github.com/looker-open-source/gzr/commit/5ed2182b94c20126f59b0678671d7c9b81c1c794))

### [0.2.60](https://www.github.com/looker-open-source/gzr/compare/v0.2.59...v0.2.60) (2023-04-11)


### Bug Fixes

* quick typo fixes for API 4.0 changes ([#168](https://www.github.com/looker-open-source/gzr/issues/168)) ([82a634e](https://www.github.com/looker-open-source/gzr/commit/82a634e77de0aaee5bd62c84092e827a2f7f6c73))

### [0.2.59](https://www.github.com/looker-open-source/gzr/compare/v0.2.58...v0.2.59) (2023-03-29)


### Bug Fixes

* migrate to API 4.0 ([#154](https://www.github.com/looker-open-source/gzr/issues/154)) ([eecdfd4](https://www.github.com/looker-open-source/gzr/commit/eecdfd41a886f2edbac528a34f83dc7a6ea83f74))

### [0.2.58](https://www.github.com/looker-open-source/gzr/compare/v0.2.57...v0.2.58) (2023-03-16)


### Bug Fixes

* temporary fix for faraday 2.x in looker-sdk ([#159](https://www.github.com/looker-open-source/gzr/issues/159)) ([d89f813](https://www.github.com/looker-open-source/gzr/commit/d89f8138587c2986352be25b59bda79d07ea2bb4))

### [0.2.57](https://www.github.com/looker-open-source/gzr/compare/v0.2.56...v0.2.57) (2023-03-16)


### Bug Fixes

* temporary fix for faraday 2.x in looker-sdk ([acdb7e8](https://www.github.com/looker-open-source/gzr/commit/acdb7e8a174cd3dde5d8c95c95e572ec331b948f))

### [0.2.56](https://www.github.com/looker-open-source/gzr/compare/v0.2.55...v0.2.56) (2022-07-14)

### Bug Fixes

- release version ([c94373c](https://www.github.com/looker-open-source/gzr/commit/c94373ce0677b4bd86e525f6a7e15b0204cb69fe))

### [0.2.55](https://github.com/looker-open-source/gzr/compare/v0.2.54...v0.2.55) (2022-07-14)

### Bug Fixes

- Added alias for folder command to point to space. ([#133](https://github.com/looker-open-source/gzr/issues/133)) ([e54ffe0](https://github.com/looker-open-source/gzr/commit/e54ffe0c8c1ba300b5d989c5b16b8a234e9623b1))
- For dashboard cat with --plans ([#131](https://github.com/looker-open-source/gzr/issues/131)) ([59c961d](https://github.com/looker-open-source/gzr/commit/59c961dca820654c8ca228fc79429079ac4825bd))

### [0.2.54](https://www.github.com/looker-open-source/gzr/compare/v0.2.53...v0.2.54) (2022-03-17)

### Bug Fixes

- Avoid API 4.0 for deprecation of spaces endpoint ([#124](https://www.github.com/looker-open-source/gzr/issues/124)) ([#125](https://www.github.com/looker-open-source/gzr/issues/125)) ([3823399](https://www.github.com/looker-open-source/gzr/commit/38233991bfc5456ac0cf3d485d12520f50a2ea76))

### [0.2.53](https://www.github.com/looker-open-source/gzr/compare/v0.2.52...v0.2.53) (2021-12-14)

### Bug Fixes

- fix version ([#121](https://www.github.com/looker-open-source/gzr/issues/121)) ([f9b0b22](https://www.github.com/looker-open-source/gzr/commit/f9b0b2237eb3c520aabc2f1ff5a63ddf6c934ce4))

### [0.2.52](https://www.github.com/looker-open-source/gzr/compare/v0.2.51...v0.2.52) (2021-12-14)

### Bug Fixes

- version number ([#119](https://www.github.com/looker-open-source/gzr/issues/119)) ([b55a892](https://www.github.com/looker-open-source/gzr/commit/b55a892d8d040ce4547924d613a590877e129322))

### [0.2.51](https://www.github.com/looker-open-source/gzr/compare/v0.2.50...v0.2.51) (2021-12-14)

### Bug Fixes

- detect if dashboard import gets a look file and vice versa, warn on importing a deleted dashboard or look ([#116](https://www.github.com/looker-open-source/gzr/issues/116)) ([a12dc25](https://www.github.com/looker-open-source/gzr/commit/a12dc2525bed55816b368306f2d05a24dc07aaf4))
- Gemfile.lock was out of date ([a4e49c3](https://www.github.com/looker-open-source/gzr/commit/a4e49c3972772e0629a8f1589172ddd136ee7e21))
- refactored look and dashboard cat commands and space export to use the same code to generate each look and dashboard file. ([#114](https://www.github.com/looker-open-source/gzr/issues/114)) ([8dadd50](https://www.github.com/looker-open-source/gzr/commit/8dadd500376e2b971c38dbcd69f507268a3e6b9e))
- remove Thor deprecation warning ([#115](https://www.github.com/looker-open-source/gzr/issues/115)) ([1100c5a](https://www.github.com/looker-open-source/gzr/commit/1100c5a24b0626c01c6248d87172c7ab624bf42f))

### [0.2.50](https://www.github.com/looker-open-source/gzr/compare/v0.2.49...v0.2.50) (2021-11-19)

### Bug Fixes

- resolved warnings in gemspec. Improved handling of live tests ([6291147](https://www.github.com/looker-open-source/gzr/commit/6291147a09f55ed095d718a7a998d5af09b716e3))

### [0.2.49](https://www.github.com/looker-open-source/gzr/compare/v0.2.48...v0.2.49) (2021-11-18)

### Bug Fixes

- Bump version ([652486c](https://www.github.com/looker-open-source/gzr/commit/652486ce6571d4fea2d3ea847c5927395aa4373e))

### [0.2.48](https://www.github.com/looker-open-source/gzr/compare/v0.2.47...v0.2.48) (2021-11-18)

### Bug Fixes

- Add release please workflow to automate releases ([6279bc6](https://www.github.com/looker-open-source/gzr/commit/6279bc68fcfd8f09f7385053767e6a9571570333))

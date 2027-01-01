# Changelog

## [0.1.2](https://github.com/Depthmark/repositories-settings/compare/v0.1.1...v0.1.2) (2027-01-01)


### Bug Fixes

* check re-runs look the pull request up and refusals fail ([#55](https://github.com/Depthmark/repositories-settings/issues/55)) ([086e2f9](https://github.com/Depthmark/repositories-settings/commit/086e2f9018fc18fdcb0512dd5f46102d85003194))
* escape attacker-controlled values in bot-rendered Markdown ([#52](https://github.com/Depthmark/repositories-settings/issues/52)) ([1a703ee](https://github.com/Depthmark/repositories-settings/commit/1a703ee69807d8b722c5727176586e4c09aac1d5))
* resolve the open code scanning alerts ([#54](https://github.com/Depthmark/repositories-settings/issues/54)) ([d241229](https://github.com/Depthmark/repositories-settings/commit/d24122974ed21948bef152dbf7441794caabee89))

## [0.1.1](https://github.com/Depthmark/repositories-settings/compare/v0.1.0...v0.1.1) (2026-12-25)


### Features

* add the helm chart ([#44](https://github.com/Depthmark/repositories-settings/issues/44)) ([3428632](https://github.com/Depthmark/repositories-settings/commit/34286324b0e5c32c04302797bba77413b22f97bc))


### Bug Fixes

* dry-run only pull requests from trusted author ([#41](https://github.com/Depthmark/repositories-settings/issues/41)) ([71c8434](https://github.com/Depthmark/repositories-settings/commit/71c8434cc32b5ceb5df07f779f06cacbeb8c9a55))

## [0.1.0](https://github.com/Depthmark/repositories-settings/compare/v0.0.2...v0.1.0) (2026-12-13)


### ⚠ BREAKING CHANGES

* check settings files against rules declared on their types ([#35](https://github.com/Depthmark/repositories-settings/issues/35))

### Features

* add check run inside Pull Request ([#32](https://github.com/Depthmark/repositories-settings/issues/32)) ([063ce09](https://github.com/Depthmark/repositories-settings/commit/063ce091e5313df4aa9374767da112460e502fa0))
* add schema validation for setting file ([#39](https://github.com/Depthmark/repositories-settings/issues/39)) ([1168d26](https://github.com/Depthmark/repositories-settings/commit/1168d26305bc48875643330ded5ce9a29b9c8be9))
* check settings files against rules declared on their types ([#35](https://github.com/Depthmark/repositories-settings/issues/35)) ([83882a6](https://github.com/Depthmark/repositories-settings/commit/83882a649c336dbc7775eb7dfefbc221903fb06c))


### Bug Fixes

* read a settings file holding only a null document as empty. ([#37](https://github.com/Depthmark/repositories-settings/issues/37)) ([05cd7ee](https://github.com/Depthmark/repositories-settings/commit/05cd7eea9e2704fffde76b1a1f72b1758e8116ac))
* yaml validation error on Issues ([#38](https://github.com/Depthmark/repositories-settings/issues/38)) ([18465d9](https://github.com/Depthmark/repositories-settings/commit/18465d9a3900d355472ec1c3cb9bc48c6a95bff0))

## [0.0.2](https://github.com/Depthmark/repositories-settings/compare/v0.0.1...v0.0.2) (2026-12-08)


### Features

* report settings drift from GitHub events without reverting it ([#24](https://github.com/Depthmark/repositories-settings/issues/24)) ([e866aa1](https://github.com/Depthmark/repositories-settings/commit/e866aa14a4e3eea63b6d46abf4528898b41d1010))
* report settings drift from GitHub events without reverting it ([#25](https://github.com/Depthmark/repositories-settings/issues/25)) ([ee06975](https://github.com/Depthmark/repositories-settings/commit/ee06975e1713631f4e84abafe5333617be4b620b))
* require a bearer token on /metrics when METRICS_AUTH_TOKEN is set ([#21](https://github.com/Depthmark/repositories-settings/issues/21)) ([47e13c5](https://github.com/Depthmark/repositories-settings/commit/47e13c5d965e8cb9422a0a3bc0246097c3607e62))
* write the PR comment and /api errors from an English and French catalog. ([#18](https://github.com/Depthmark/repositories-settings/issues/18)) ([b114af8](https://github.com/Depthmark/repositories-settings/commit/b114af8434c3cb68f670b3c2e3c5cc17278845d3))


### Bug Fixes

* remove release-as ([#22](https://github.com/Depthmark/repositories-settings/issues/22)) ([5d548b5](https://github.com/Depthmark/repositories-settings/commit/5d548b5bc79af7a2c66d9c393ac827ae822ee546))

## 0.0.1 (2026-12-04)


### ⚠ BREAKING CHANGES

* call GitHub webhook through go-ghkit ([#17](https://github.com/Depthmark/repositories-settings/issues/17))

### Features

* add collapse on validation schema ([28d4397](https://github.com/Depthmark/repositories-settings/commit/28d43974a86927539a8f67080fa1fe68c262359a))
* initial commit of the service ([ac9967b](https://github.com/Depthmark/repositories-settings/commit/ac9967bd9073327c59eaf223e48d925c5311b7f5))
* initial frame for the repository settings ([2767ff2](https://github.com/Depthmark/repositories-settings/commit/2767ff2cd0965c0444bf285314c7c41aebfb4d30))


### Bug Fixes

* accept onluy true or false for settings booleans ([9f16eae](https://github.com/Depthmark/repositories-settings/commit/9f16eaee671202c6dae5c0ccf40ae8b723cc800b))
* accept onluy true or false for settings booleans ([182d715](https://github.com/Depthmark/repositories-settings/commit/182d7150becdf976c932695e6fcecf878d5807ac))
* ensure no regression for branch protection when missing fields ([35ace44](https://github.com/Depthmark/repositories-settings/commit/35ace44b2d26ab75ea563dfcafc9f584a8a91ab9))
* ensure no regression for branch protection when missing fields ([025a4c0](https://github.com/Depthmark/repositories-settings/commit/025a4c093bd20e070565045c685475434c5d326c))
* force release-as and cleanup changelog ([85e2bf8](https://github.com/Depthmark/repositories-settings/commit/85e2bf810323dca0683444aaa195cd90b1d74654))
* run PR commands against the PR head and the caller's real permission ([0704611](https://github.com/Depthmark/repositories-settings/commit/0704611e868ae2085fe0ff162fce4b2f0d519c20))
* run PR commands against the PR head and the caller's real permission ([782d609](https://github.com/Depthmark/repositories-settings/commit/782d609c3bce982b2ef83c451f8956e709abf941))


### Code Refactoring

* call GitHub webhook through go-ghkit ([#17](https://github.com/Depthmark/repositories-settings/issues/17)) ([a4a4f19](https://github.com/Depthmark/repositories-settings/commit/a4a4f19424be719397aba4f8ac650237f52d5e32))

## Changelog

# Changelog

## [0.5.0](https://github.com/BeamFoundry/rays-fiber/compare/v0.4.0...v0.5.0) (2027-01-02)


### ⚠ BREAKING CHANGES

* **core,controllers,security:** FiberConfig, FiberListenConfig, and FiberPathFilter are now grouped by the derived FiberServer attribute instead of Server; migrate Fiber components (and multi-framework HttpSecurity beans) from `Server` to `FiberServer`. DefaultAppProvider has been renamed to DefaultFiberAppProvider.
* **controllers:** FiberAppProvider.Provide now accepts a controller pointer reflect.Type and returns (*fiber.App, Error) instead of taking a server name string, and FiberAppProvider.Default() has been removed.

### Features

* **controllers:** add per-controller FiberErrorHandler and type-bas… ([#36](https://github.com/BeamFoundry/rays-fiber/issues/36)) ([de6c858](https://github.com/BeamFoundry/rays-fiber/commit/de6c85896646ae64076919101e3b892227a986eb))
* **controllers:** optimize controller method dispatch and add factor… ([#39](https://github.com/BeamFoundry/rays-fiber/issues/39)) ([21c49f0](https://github.com/BeamFoundry/rays-fiber/commit/21c49f0530dd1b059996c2fdc039cd12efd93ae7))
* **core,controllers,security:** adopt FiberServer, autoconfig, and security hot-path optimizations ([#45](https://github.com/BeamFoundry/rays-fiber/issues/45)) ([128f616](https://github.com/BeamFoundry/rays-fiber/commit/128f616f23369c20b773286291dee808c001a217))
* **middleware:** sync middleware configs, interfaces, and Deprecation with Fiber v3.8.0 ([#52](https://github.com/BeamFoundry/rays-fiber/issues/52)) ([7210daf](https://github.com/BeamFoundry/rays-fiber/commit/7210daf0a7c30083ab0ab4cef886463347d2c3c2))


### Bug Fixes

* **scripts,middleware:** address CodeRabbit PR [#58](https://github.com/BeamFoundry/rays-fiber/issues/58) review findings ([eccbf99](https://github.com/BeamFoundry/rays-fiber/commit/eccbf991495649aad695bbb8296054de6186e676))
* **scripts:** handle dropped next-release extra-files in prepare-release ([11f0e0a](https://github.com/BeamFoundry/rays-fiber/commit/11f0e0a44ca7964159cdfe2b884ecdbb4c0f88bd))


### Miscellaneous Chores

* **main:** prepare release 0.5.0 ([79bdb54](https://github.com/BeamFoundry/rays-fiber/commit/79bdb54c346f8ef8e06ca62a00ed0d46ad9a9537))
* **next:** prepare release 0.5.0-rc.1 ([ccac39c](https://github.com/BeamFoundry/rays-fiber/commit/ccac39c56e08d9424092d963d640fa248b4e97f5))

## [0.4.0](https://github.com/BeamFoundry/rays-fiber/compare/v0.3.2...v0.4.0) (2026-12-03)


### Features

* **otel,controllers:** add contrib otel middleware, Optional provider injection, and TransactionManager context binding ([18e6ba1](https://github.com/BeamFoundry/rays-fiber/commit/18e6ba16d69ae335a52df0635ad42e8edd256459))
* **otel:** add capturing Locals ([#30](https://github.com/BeamFoundry/rays-fiber/issues/30)) ([4b913f0](https://github.com/BeamFoundry/rays-fiber/commit/4b913f070c7508ee91b48f4b63226c6cb05fd79c))
* **otel:** bind TransactionManager request context and support rays-otel providers ([cc7f52e](https://github.com/BeamFoundry/rays-fiber/commit/cc7f52e68568922f46d130856b074a8fd677010e))


### Bug Fixes

* **controllers,otel:** keep DefaultAppProvider route-free and verify Otel pre-tx ordering ([3adc656](https://github.com/BeamFoundry/rays-fiber/commit/3adc656d32d46eef675b87335614c9bc0ddfcfa5))
* **controllers,otel:** run controller-level pre-tx handlers before HttpSecurity ([d5a2245](https://github.com/BeamFoundry/rays-fiber/commit/d5a22453e2e90a7c54d6216c1962a9633604c7b4))
* **release:** fix release-please configuration for module tagging ([#25](https://github.com/BeamFoundry/rays-fiber/issues/25)) ([7949372](https://github.com/BeamFoundry/rays-fiber/commit/7949372cf51af622f333cab6978dc0d026fe5350))


### Miscellaneous Chores

* **rays:** update "rays" to version v0.5.0-rc3 ([a7a2715](https://github.com/BeamFoundry/rays-fiber/commit/a7a2715a19640624243a6ae16b070eab1e3cbce3))
* **release:** prepare version v0.4.0 ([d82c8d9](https://github.com/BeamFoundry/rays-fiber/commit/d82c8d91dcf9cd45691d2a0f215867997a5b7c9c))
* **release:** prepare version v0.4.0-rc.1 ([fc368b5](https://github.com/BeamFoundry/rays-fiber/commit/fc368b553d7263b9576fcfa28585b2f1d6ba396f))
* **release:** prepare version v0.4.0-rc.1 ([0210b53](https://github.com/BeamFoundry/rays-fiber/commit/0210b53b4bcedf59a10bae47ecf51a6c036c0377))

## [0.3.2](https://github.com/BeamFoundry/rays-fiber/compare/v0.3.1...v0.3.2) (2026-11-20)


### Bug Fixes

* **controllers:** add QUERY HTTP method support and update default configuration ([c2bc62c](https://github.com/BeamFoundry/rays-fiber/commit/c2bc62ce58ba54c9dfcb34b0a8b960d245c5d47b))
* **security:** cast data to fiber.Map in RenderView to pass locals to views ([17f01b4](https://github.com/BeamFoundry/rays-fiber/commit/17f01b4c1562992effd9ff1367b602b74f7536f3))

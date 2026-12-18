# Changelog

## [1.2.0](https://github.com/buehler/proton_contact_bridge/compare/v1.1.0...v1.2.0) (2026-12-17)


### Features

* add group edit functions ([53b7b71](https://github.com/buehler/proton_contact_bridge/commit/53b7b71b3e437286a1edc607a89f66b6270a7954))
* **calendar:** sync birthdays and anniversaries ([d3bf430](https://github.com/buehler/proton_contact_bridge/commit/d3bf4306fb3eb5ba37df5d7dc5ebba8de1dd1619))
* **groups:** allow add contact directly from group ([fc44905](https://github.com/buehler/proton_contact_bridge/commit/fc449051757b1423b0609475bc75e4ac45a20bb7))
* **groups:** show progress for parallel mutations ([2509a80](https://github.com/buehler/proton_contact_bridge/commit/2509a80ec8f7547cb87038b491843a1dbeb56b84))
* **settings:** show about information ([f9a716d](https://github.com/buehler/proton_contact_bridge/commit/f9a716d85bff538dbf0e44b2e327ce3654bc43c5))
* **sync:** add reset db and force sync buttons ([ca701bd](https://github.com/buehler/proton_contact_bridge/commit/ca701bd075d68484972e0ef7260f7cc1358ae0f7))
* **sync:** parallelize the sync with limit 5 ([b35eacc](https://github.com/buehler/proton_contact_bridge/commit/b35eacc4d4ffe900a2eba65726900c082e37772e))
* **sync:** show sync progress (x/y synced) ([6fb0142](https://github.com/buehler/proton_contact_bridge/commit/6fb0142ac95c296836ef09d0d7de78406470370c))


### Bug Fixes

* **auth:** focus and auto-submit login OTP ([7fe609c](https://github.com/buehler/proton_contact_bridge/commit/7fe609cb664ac51381e699cabac1324fe639d089))
* dart analyzer version ([f783c4c](https://github.com/buehler/proton_contact_bridge/commit/f783c4cc7fa5feaf81d7c4315cbcacda6a3106ba))
* header name in logs ([41bf2b2](https://github.com/buehler/proton_contact_bridge/commit/41bf2b2788addc8655fe0a118a7a3cd14cfd2405))
* pin dependencies in native lib ([605a335](https://github.com/buehler/proton_contact_bridge/commit/605a335316ad908c9c102758627d9534a1a2b73b))
* **settings:** clip birthday calendar picker to rounded corners ([c89fcf8](https://github.com/buehler/proton_contact_bridge/commit/c89fcf837cec5662fa5fe6a50e134aa182264cdf))
* **sync:** allow sync with empty contacts ([bb9e3dc](https://github.com/buehler/proton_contact_bridge/commit/bb9e3dc5801189fc2dae8946900f2094534409b8))
* **sync:** keep the screen awake through birthday sync and calendar cleanup ([756359c](https://github.com/buehler/proton_contact_bridge/commit/756359cc7c7fe6e9b3b52a389bec2765dbdbd23b))
* **ui:** apply Kincrypt switch colors ([82d85d0](https://github.com/buehler/proton_contact_bridge/commit/82d85d0ab46fdb711067cc204355b1f05f306fca))
* **ui:** correct Apple header contrast and spacing ([6248948](https://github.com/buehler/proton_contact_bridge/commit/6248948805eeafbef5ddeac925d0c0d5b6ebb479))
* **ui:** human verification allows more space ([8b4d45f](https://github.com/buehler/proton_contact_bridge/commit/8b4d45f1d343e006c840f80ec9ac7ace68566894))
* **ui:** theme modal bottom sheet backgrounds ([b20b0a5](https://github.com/buehler/proton_contact_bridge/commit/b20b0a5ef43e1fddec31abc0d4dd8c2db3766030))

## [1.1.0](https://github.com/buehler/proton_contact_bridge/compare/v1.0.0...v1.1.0) (2026-09-29)


### Features

* **android:** add local contact provider for the phone ([0f110f8](https://github.com/buehler/proton_contact_bridge/commit/0f110f80339a6f1ec84381b362d5f71caa986166))
* **ios:** add possibility to reset/force-sync contact provider ([75812d0](https://github.com/buehler/proton_contact_bridge/commit/75812d099e160fc8d819b5e19897b8289687a247))


### Bug Fixes

* dont show groups twice ([c1b8a17](https://github.com/buehler/proton_contact_bridge/commit/c1b8a17bc59316089f7dbea1f3d6840da244a947))
* **macos:** correctly open file picker to upload images for contacts ([1aede34](https://github.com/buehler/proton_contact_bridge/commit/1aede34831714e846a465b46c3e4c25f32a9fa24))
* prevent crash with only one ui element in drag and drop ([c1b8a17](https://github.com/buehler/proton_contact_bridge/commit/c1b8a17bc59316089f7dbea1f3d6840da244a947))
* reordering ui handles ([c1b8a17](https://github.com/buehler/proton_contact_bridge/commit/c1b8a17bc59316089f7dbea1f3d6840da244a947))

## 1.0.0 (2026-09-21)


### Features

* add "favorites" functionality via custom vcard field ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* add dark and light theme support ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* add functionality for contacts details and everything contact related ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* add group functionality via vcard CATEGORIES ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* add settings to change how contacts are displayed ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* **android:** add android app ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* initial version of KinCrypt ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* **ios:** add background sync process ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* **ios:** add contact provider extension for ios ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* **logout:** correctly delete database on logout ([b50173d](https://github.com/buehler/proton_contact_bridge/commit/b50173d290848aa2b06c060c477b5245a52ae666))
* **macos:** add macos app ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* proton based auth (SRP) ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))
* synchronization of contacts into local database ([7d3744d](https://github.com/buehler/proton_contact_bridge/commit/7d3744d3b1f2f26a758ddd1254ee4ec2a36ded26))


### Bug Fixes

* correctly pad date values ([9336409](https://github.com/buehler/proton_contact_bridge/commit/9336409c48ca783e7bac7829ea49f7d5e5df5d54))
* **macos:** correctly state nonexempt encryption in plist ([73eecb2](https://github.com/buehler/proton_contact_bridge/commit/73eecb2aa12812b06fec27c5dbaf42460e185dea))
* **native:** correctly delete database on logout ([128bba6](https://github.com/buehler/proton_contact_bridge/commit/128bba60b96bc8e44174ed718e1065e864640abc))
* **UI:** overflow in human verification page ([2771e07](https://github.com/buehler/proton_contact_bridge/commit/2771e07187490741497910e28151c7f3faaf258e))

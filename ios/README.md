# Shopfront iOS app

SwiftUI, one endpoint enum per feature in `Shopfront/Networking/Endpoints.swift`.

Part of Shopfront, a demo of [enola](https://github.com/enola-labs/enola) in CI across
several apps. The system, its CI and the scenarios to try are described in the
[README at the root](../README.md).

## Build

```sh
xcodegen generate
xcodebuild -project Shopfront.xcodeproj -scheme Shopfront -destination 'generic/platform=iOS Simulator' build
```

## enola

`enola-intent.yaml` declares the layer order the `architecture` job grades this app
against.

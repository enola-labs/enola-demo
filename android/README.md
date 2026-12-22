# Shopfront Android app

Kotlin, Compose, Retrofit (`data/api/ShopfrontApi.kt`).

Part of Shopfront, a demo of [enola](https://github.com/enola-labs/enola) in CI across
several apps. The system, its CI and the scenarios to try are described in the
[README at the root](../README.md).

## Build

```sh
./gradlew :app:assembleDebug
```

## enola

`enola-intent.yaml` declares the layer order the `architecture` job grades this app
against.

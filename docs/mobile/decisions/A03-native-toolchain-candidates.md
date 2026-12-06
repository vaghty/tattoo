# A03 preparatory note — Android toolchain, not accepted pins

Status: draft; native build was not run and `A03` depends on A01 acceptance.
The embedded plan's stack is not installed Android source in the baseline.

- The [official Expo SDK matrix](https://docs.expo.dev/versions/latest/#each-expo-sdk-version-depends-on-a-react-native-version)
  maps one SDK to one React Native line. Candidate pairings listed include
  57/RN 0.86 and 58/RN 0.88; both show compile/target configurations in
  the Android support table. Check package registry stable release,
  compatible versions of every required native module, and the final OS
  floor before choosing; do not copy web React versions into the app.
- A local development build and reproducible Gradle project are prerequisites,
  not Expo Go or a mandatory remote build. Use pinned Node, package manager,
  exact SDK/RN/Hermes/AGP/Gradle/JDK/Android SDK and ABI. [Android JDK and
  AGP guidance](https://developer.android.com/build/jdks) resolves build-JDK
  compatibility; the available JDK alone does not establish a buildable setup.
- Verify [Android 16 KB compatibility](https://developer.android.com/guide/practices/page-sizes)
  for packaged native libraries with a release-like APK/AAB and a suitable
  emulator/physical device. Store target/API approval remains a release gate.
- Expo documents [Android SQLCipher support](https://docs.expo.dev/versions/latest/sdk/sqlite/)
  as a native configuration/build option, not something proven by pure JS
  tests. Private durable storage stays off until explicit policy approval.
- The [SecureStore documentation](https://docs.expo.dev/versions/latest/sdk/securestore/)
  explains automatic backup configuration and the need for explicit exclusion
  when overriding backup rules. That does not automatically protect SQLite,
  image files or the account index; inspect the merged native manifest and run
  restore/key-invalidation tests.
- Known local baseline: OpenJDK 21 Java runtime present; full JDK/javac unverified; no Android SDK manager, adb, emulator or
  Gradle wrapper in the checkout. No credentials, native binary or Play/Bazaar
  registration created. Treat `com.vaghty.app` and API 26 as unconfirmed.

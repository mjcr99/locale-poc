## Spreak Localization Tests

This project replicates the testing work from the `localization-tests` repository but using the **vorlif/spreak** library.

### `main.go` file

Refer [here](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file#maingo-file).

### `i18n/i18n.go` file
The usage of this library makes neccessary using another dependency to extract the available locales, since this capability is not built-in. The [Xuanwo/go-locale](https://github.com/Xuanwo/go-locale) external dependency is the used one to extract the available locales.

The vorlif/spreak library supports built-in fallback mechanism, **but it only supports fallback for one language, to support multiple language fallback the implementation is tweaked.**. By creating different `*spreak.Localizer` variables, one is able to implement by-hand the N-fallback capabilities but the implementation is trickier than the options using [leonelquinteros/gotext](https://github.com/leonelquinteros/gotext) or [snapcore/go-gettext](https://github.com/snapcore/go-gettext).

### `locale` folder

[Refer here](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file#locale-folder).

### Test Results

<details><summary>LANGUAGE=pt:es go run main.go</summary>

Both locales are set when running the script. Portuguese is used as the main translation source.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=pt:es go run main.go
=== Internationalization Edge Case Test ===
Active languages: [pt es]
Primary language: pt

1. Static:
Conectado ao Red Hat Subscription Management

2. Interpolation:
Conectando node-01 a AWS

3. Pluralization (Simple):
Encontrado 1 erro
Encontrados 5 erros

4. Pluralization (Complex):
Eliminados 3 ficheiros de /var/log

5. Contextual:
Ficheiro
Ficheiro

6. Contextual + Formatting:
Conectado: node-01
```

</details>

<details><summary>LANGUAGE=es:pt go run main.go</summary>

Spanish is used as the main translation source. When a translation is missing in Spanish (like "Connected to Red Hat Subscription Management"), the system falls back to Portuguese, which has the complete translation.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=es:pt go run main.go
=== Internationalization Edge Case Test ===
Active languages: [es pt]
Primary language: es

1. Static:
Conectado ao Red Hat Subscription Management

2. Interpolation:
Conectado node-01 a AWS

3. Pluralization (Simple):
Encontrado 1 error
Encontrado 5 errores

4. Pluralization (Complex):
Eliminados 3 archivos de /var/log

5. Contextual:
archivo
fichero

6. Contextual + Formatting:
Estado: node-01 conectado
```

</details>

<details><summary>go run main.go</summary>

No locale environment variable is set, defaults to English.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ go run main.go
=== Internationalization Edge Case Test ===
Active languages: [en-US]
Primary language: en-US

1. Static:
Connected to Red Hat Subscription Management

2. Interpolation:
Connecting node-01 to AWS

3. Pluralization (Simple):
Found 1 error
Found 5 errors

4. Pluralization (Complex):
Deleted 3 files from /var/log

5. Contextual:
File
File

6. Contextual + Formatting:
Connected: node-01
```

</details>

<details><summary>LANGUAGE=cn go run main.go</summary>

Non-available locale is provided, falls back to English.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=cn go run main.go
=== Internationalization Edge Case Test ===
Active languages: [und]
Primary language: und

1. Static:
Connected to Red Hat Subscription Management

2. Interpolation:
Connecting node-01 to AWS

3. Pluralization (Simple):
Found 1 error
Found 5 errors

4. Pluralization (Complex):
Deleted 3 files from /var/log

5. Contextual:
File
File

6. Contextual + Formatting:
Connected: node-01
```

</details>

<details><summary>LANGUAGE=es_AR go run main.go</summary>

The requested `es_AR` locale is not available, but the more generic `es` is used successfully.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=es_AR go run main.go
=== Internationalization Edge Case Test ===
Active languages: [es-AR]
Primary language: es-AR

1. Static:
Connected to Red Hat Subscription Management

2. Interpolation:
Conectado node-01 a AWS

3. Pluralization (Simple):
Encontrado 1 error
Encontrado 5 errores

4. Pluralization (Complex):
Eliminados 3 archivos de /var/log

5. Contextual:
archivo
fichero

6. Contextual + Formatting:
Estado: node-01 conectado
```

</details>

### Summary

This POC demonstrates that implementing localization in Go using **vorlif/spreak** is a valid alternative to implement localization capabilities. Since it's capable to cover all of our requirements.

**Trade-offs:**
- No built-in system locale detection (requires custom implementation)
- No built-in language fallback chain (requires custom implementation with multiple localizers)
- Slightly more verbose setup code due to manual implementation for fallback chain implementation.

## Go-Gettext Localization Tests

This project replicates the testing work from the `localization-tests` repository but using the **snapcore/go-gettext** library.

### `main.go` file

Refer [here](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file#maingo-file).

### `i18n/i18n.go` file
This library implements the `UserLanguages()` function that retrieves the available locales in the system. This is a capability the [gotext based POC](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file) does not implements out-of-the-box. **Using this library, avoids adding the [Xuanwo/go-locale](https://github.com/Xuanwo/go-locale) external dependency.**

Also comparing with the [gotext based POC](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file) it does not need the implementation of the `GetAvailableLocales(path string)` since the own library get this information and it does not need to be treated to match the available translations for the testing tool, as it has been needed for the [gotext based POC](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file), so the implementation is simplified in comparison.

### `locale` folder

[Refer here](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file#locale-folder).

### Some testing runs

<details><summary>LANGUAGE=pt:es go run main.go </summary>

Both available locales are set when running the script, since both are available in the `locale` folder, both are recognised as valid languages. `pt` is used as main translation source, as it is complete, everything is completed with this translation.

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

Both available locales are set when running the script, since both are available in the `locale` folder, both are recognised as valid languages. `es` is used as main translation source, but the following sections is detected to be missing, so it's completed using `pt` option:


```console
#: main.go:20
msgid "Connected to Red Hat Subscription Management"
msgstr ""
```

Returning the following run:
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

No locale is provided calling the script, it directly used the default english translation.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ go run main.go
=== Internationalization Edge Case Test ===
Active languages: [en_US.UTF-8]
Primary language: en_US.UTF-8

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

Non available locale is provided calling the script, it directly uses the default english translation.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=cn go run main.go
=== Internationalization Edge Case Test ===
Active languages: [cn]
Primary language: cn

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

The requested `es_AR` locale is not available, but the more generic `es`, is used:

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=es_AR go run main.go
=== Internationalization Edge Case Test ===
Active languages: [es_AR]
Primary language: es_AR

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

### Summarizing
This POC demonstrates that implementing localization in Go using [canonical/go-gettext](https://github.com/canonical/go-gettext) would be an even better solution than using the [leonelquinteros/gotext](https://github.com/leonelquinteros/gotext).

All the fallback testing has shown in possitives results as the [gotext based POC](https://github.com/mjcr99/locale-poc/tree/macano/test-gotext?tab=readme-ov-file), but the fact it has built-in support for detecting the system locales, and the fact that with it it's not needed to implement a function like `GetAvailableLocales(path string)`, means this option could be better.

We should also take into account that this library seems to be less maintained than `gotext`.
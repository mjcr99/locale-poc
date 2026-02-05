## Description
This POC tests the feasibility of implementing localization capabilities using the [leonelquinteros/gotext](https://github.com/leonelquinteros/gotext) library.

### `main.go` file
In the `main.go`, there are different printed strings to test various scenarios and corner cases, in order to cover all the possible scenarios we would like to manage for localization capabilities. It also prints the main locale in use and the available fallbacks. The following cases are tracked:

* Basic translation (T): the translated string **does not** have any parameters .

* Formatting with Variables (TF): the translated string **does** have a parameter.

* Simple Plurals (TN): the translated string changes with plurals.

* Plurals with formatting (TNF): the translated string changes with plurals and is also formatted ; practically, it is the same as the previous one.

* Context-based translation (TC): the same word in one language can be translated into different words based on context.

* Context with Formatting (TCF): the same use case as the previous one but with formatting .

### `i18n/i18n.go` file
The `i18n/i18n.go` implements the wrappers (T, TF, TN, TNF...) to cover different translation requirements , and also the two main functions explained below:

* `GetAvailableLocales(path string)`: it returns a colon-separated string containing the match between system-configured locales and available locales for the testing script.

* It retrieves the system-configured locales by making use of [Xuanwo/go-locale](https://github.com/Xuanwo/go-locale), which is currently mentioned in the RHC source code ; it seems to be the best option . I have also found this other option: [coffeeneyt/gocale](https://github.com/coffeeneyt/gocale) , but it only checks the [LANG variable](https://github.com/coffeeneyt/gocale/blob/master/language/language.go#L271), while the previous option checks more [options](https://github.com/Xuanwo/go-locale/blob/0f729b1c6e6f8b052e3e8b9dc7b67c359fe00ead/locale_shared.go#L28) and orders them based on [ Unix convention](https://github.com/Xuanwo/go-locale/blob/0f729b1c6e6f8b052e3e8b9dc7b67c359fe00ead/locale_shared.go#L41).

* After retrieving the previous information, the available translations for the testing script are checked by looking for their containing folder ; for this example, `es` and `pt` are available. This means if any of the locales retrieved with [Xuanwo/go-locale](https://github.com/Xuanwo/go-locale) are present in the translations, they will be added to the translation fallback list returned by this function.

* `Init(path string)`: it internally calls `GetAvailableLocales`, gets the translation fallback list, and configures a gotext object as follows:
```golang
gotext.Configure(path, languages, "messages")
```

* This way, the gotext object knows where to find available locales with the `path` argument and is aware of the translation fallback list with the `languages` computed by `GetAvailableLocales()`. The `messages` argument is used to let the object know that the binary `.mo` files for every available translation have this name but are located in a different folder. Probably, it's also possible to give each translation a unique name, such as `es.mo` or `pt.mo`, but I haven't been able to make it work this way.

### `locale` folder
This folder simply contains the available translations ; just for reference, some comments are worth mentioning at this point.

* Extracted `messages.pot` using the following command:
```console
xgettext --keyword=T --keyword=TF --keyword=TN:1,2 --keyword=TNF:1,2 --keyword=TC:1c,2 --keyword=TCF:1c,2 -o locale/messages.pot main.go
```

The used [leonelquinteros/gotext](https://github.com/leonelquinteros/gotext) library provides a `cli` tool to extract these files, but it's intended to work with the translating functions implemented by the library ; it will look for `Get`, `GetN`, or `GetC`. Using `xgettext` directly for the `C` language, as it's the default one (and lacks Golang support), has obtained the chains with no problems, and it is more flexible since , with the `--keyword` parameter, the required chains and the interesting parameters have been easy to extract.

* The translations have been created using the following command, and the translations have been filled:
```console
msginit -i locale/messages.pot -l es -o locale/es/LC_MESSAGES/es.po
```

* Finally , the translated `.po` files are compiled with the following command:
```console
msgfmt locale/es/LC_MESSAGES/es.po -o locale/es/LC_MESSAGES/messages.mo
```

* It's worth mentioning that the translation for the `locale/es/LC_MESSAGES/es.po` lacks the following section ; this has been done to properly test if the fallback works as expected .

```console
#: main.go:20
msgid "Connected to Red Hat Subscription Management"
msgstr ""
```


### Some testing runs

<details><summary>LANGUAGE=pt:es go run main.go </summary>

Both available locales are set when running the script, since both are available in the `locale` folder, both are recognised as valid languages. `pt` is used as main translation source, as it is complete, everything is completed with this translation.

```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=pt:es go run main.go 
Detected system locale chain: pt:es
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

<details><summary>LANGUAGE=es:pt go run main.go </summary>

Both available locales are set when running the script, since both are available in the `locale` folder, both are recognised as valid languages. `es` is used as main translation source, but the following sections is detected to be missing, so it's completed using `pt` option:


```console
#: main.go:20
msgid "Connected to Red Hat Subscription Management"
msgstr ""
```

Returning the following run:
```console
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=es:pt go run main.go
Detected system locale chain: es:pt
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
Detected system locale chain: 
=== Internationalization Edge Case Test ===
Active languages: []
Primary language: 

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
Detected system locale chain: 
=== Internationalization Edge Case Test ===
Active languages: []
Primary language: 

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
macano@macano-thinkpadt14gen5:~/Desktop/lv_vagrant/share/go_tests/localization-tests$ LANGUAGE=cn go run main.go
Detected system locale chain: 
=== Internationalization Edge Case Test ===
Active languages: []
Primary language: 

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

Additional data:
* After a good amount of time of having weird behavior when testing the fallback mechanism I figured out the tested library version (1.7.2) was lacking this [commit](https://github.com/leonelquinteros/gotext/commit/327cad9a8b9c87ffa8a5ae3c232b10787bdcc232), which actually fixes the weird behavior when falling back, which was causing the mixing of different translation even the first one was available when dealing with plurals. This means, it has been neccessary to add the used library this way:

```console
github.com/leonelquinteros/gotext v1.7.3-0.20250818235905-270f280ba544
```

* Importing the library this way, the implementation works well and no weird behavior is found, as seen in the `testing runs`.

### Summarizing
This POC demonstrates that implementing localization in Go using [leonelquinteros/gotext](https://github.com/leonelquinteros/gotext) is not only feasible but also robust enough to cover the real-world scenarios required by the project. 

The wrapper approach (T, TF, TN, TCF...) provides an abstraction layer that keeps application code readable while supporting formatting, pluralization, contextual translations, and fallbacks in a consistent manner.

The fallback mechanism has been thoroughly validated across multiple scenarios:

* Complete primary locale
* Partially translated primary locale with fallback
* No locale specified
* Unsupported locale requested
* Region-specific locale resolution (es_AR -> es)

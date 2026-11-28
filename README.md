[![Release](https://github.com/Ma-Vin/typewriter/actions/workflows/go-release.yaml/badge.svg?branch=release%2Fv1.5.0)](https://github.com/Ma-Vin/typewriter/actions/workflows/go-release.yaml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ma-vin/typewriter.svg)](https://pkg.go.dev/github.com/ma-vin/typewriter)

# Typewriter

This repository provides a GoLang logging package, which are inspired by some Log4j features like package specific enablement.

## Sonar analysis

* [![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=alert_status&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)
* [![Reliability Rating](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=reliability_rating&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)  [![Bugs](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=bugs&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)
* [![Security Rating](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=security_rating&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)  [![Vulnerabilities](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=vulnerabilities&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)
* [![Maintainability Rating](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=sqale_rating&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)  [![Technical Debt](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=sqale_index&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)  [![Code Smells](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=code_smells&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)
* [![Coverage](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=coverage&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)
* [![Duplicated Lines (%)](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=duplicated_lines_density&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)  [![Lines of Code](https://sonarcloud.io/api/project_badges/measure?project=ma-vin%3Atypewriter&metric=ncloc&branch=release%2Fv1.5.0)](https://sonarcloud.io/summary/new_code?id=ma-vin%3Atypewriter&branch=release%2Fv1.5.0)

## Usage

### Logging

#### Access

The logger can be accessed via importing `github.com/ma-vin/typewriter/logger` and using the `Log()` method at `logger` package. This will return a struct implementing the `Logger` interface.
There are also the same methods directly in the `logger` package, but without returning an interface.
If you use `Log()` in combination with `Close()` afterwards, keep in mind that the appenders used by the logger returned by `Log()` might referenced a closed appender (A closed appender will not write any log entries).

#### Log Methods

There are permutations of the following categories for each severity

* log without additional parameters, e.g. `Information(args ...any)`
* log with correlation id, e.g. `InformationWithCorrelation(correlationId string, args ...any)`
* log with custom values map, e.g. `InformationCustom(customValues map[string]any, args ...any)`
* log with correlation id from context, e.g. `InformationCtx(context context.Context, args ...any)`
* message format with args, e.g. `Informationf(format string, args ...any)`
* panic (only for warning, error and fatal) e.g. `ErrorWithPanic(args ...any)`
* exit (only for fatal) e.g. `FatalWithExit(args ...any)`

Arguments are handled in the manner of `fmt.Sprint`/`fmt.Sprintf`

In addition, there exists an indicator if the severity is enabled or not.

The `error` and `fatal` variants without `panic` and `exit` return an `error` interface with log message at `Error()`.

### Configuration

Configuration is currently possible via environment variables or an properties file.

#### Configuration by file

To use a configuration file by setting an environment variable `TYPEWRITER_CONFIG_FILE` with a path to a properties file.
If this environment variable is set, all others will be ignored. Nevertheless, the same property names are used by both.
It is possible to use single line comments `#`,`//` or `--` and multiline comments with begin at `/*` and end at `*/`.

If the configuration is not loaded by environment variables or `TYPEWRITER_CONFIG_FILE`.
The directory of the executable (Determined by `os.Executable()` with all its limitations) is checked for existence of a file with name `typewriter.properties`.
If there exists one, its absolute path is set in the environment variable `TYPEWRITER_CONFIG_FILE` and the config will be load via `Configuration by file`.

#### Log levels

The log level can be set via `TYPEWRITER_LOG_LEVEL` with one of the following values:

* `DEBUG`
* `INFO` or `INFORMATION`
* `WARN` or `WARNING`
* `ERROR`
* `FATAL`

The default log level is `ERROR`

#### Appender

There are two types of appender at the moment. They can be configured by setting `TYPEWRITER_LOG_APPENDER_TYPE` with one of the following values:

* `STDOUT`: Standard output appender
* `FILE`: File appender which writes to a file
  * The target file of the appender has to be configured by setting the path to `TYPEWRITER_LOG_APPENDER_FILE`
  * Renaming of the log file with existing entries at a specific point in time can be configured with a cron expression at `TYPEWRITER_LOG_APPENDER_CRON_RENAMING` (allowed characters are `* , - /`. The day of week is zero based)
  * Renaming of the log file with existing entries, if a limit of bytes will be exceeded by next log entry, can be configured by an integer at `TYPEWRITER_LOG_APPENDER_SIZE_RENAMING` (`kb`/`KB` or `mb`/`MB` can be added). This value will be ignored if `TYPEWRITER_LOG_APPENDER_CRON_RENAMING` is set also.
* Your id of a registered custom appender
* It is possible to use multiple appenders in parallel by setting them as comma separated list

The default appender is the standard output one

#### Formatter

There are three types of formatter which provides the texts to log for the appender. They can be configured by setting `TYPEWRITER_LOG_FORMATTER_TYPE` with one of the following values:

* `DELIMITER`: The record information will be appended and delimited with a given sign. They can be set `TYPEWRITER_LOG_FORMATTER_PARAMETER_<x>` where `<x>` has to be replaced by the following values:
  1. `DELIMITER` the delimiting signs. The default value of the delimiter is ` - `.
  2. `TIME_LAYOUT` time layout. Default value of `time.RFC3339`
  3. `SEQUENCE_ACTIVE` indicator whether to log the sequence number or not. Default `true`
  4. `SEVERITY_ANSI_COLORED` indicator whether to log the severity with an ansi colored escape (`\033` is used as escape code). Default `false`
* `TEMPLATE`: The records will be derived from three templates and time layout. They can be set `TYPEWRITER_LOG_FORMATTER_PARAMETER_<x>` where `<x>` has to be replaced by the following values:
  1. `TEMPLATE` template for writing time, severity and the message. Default `[$time] $seq $sev: $msg` (or `[$time] $sev: $msg` if sequence inactive)
  2. `TEMPLATE_CORRELATION` template for writing time, severity, correlationID and the message. Default `[$time] $seq $sev $corr: $msg` (or `[$time] $sev $corr: $msg` if sequence inactive)
  3. `TEMPLATE_CUSTOM` template for writing time, severity, message and custom value map. Default `[$time] $seq $sev: $msg` (or `[$time] $sev: $msg` if sequence inactive)
  4. `TIME_LAYOUT` time layout. Default value of `time.RFC3339`
  5. `SEQUENCE_ACTIVE` indicator whether to log the sequence number or not. Default `true`
  6. `SEVERITY_ANSI_COLORED` indicator whether to log the severity with an ansi colored escape (`\033` is used as escape code). Default `false`
  7. `TEMPLATE_TRIM_SEVERITY` indicator whether to trim severity text or to add space at warn and info to algin following elements. Default `false`
  8. `TEMPLATE_CALLER` like 1. with caller function, file and line placed in front of message. Default `[$time] $seq $sev $func($file.$line): $msg` (or `[$time] $sev $func($file.$line): $msg` if sequence inactive)
  9. `TEMPLATE_CALLER_CORRELATION` like 2. with caller function, file and line placed in front of message. Default `[$time] $seq $sev $corr $func($file.$line): $msg` (or `[$time] $sev $corr $func($file.$line): $msg` if sequence inactive)
  10. `TEMPLATE_CALLER_CUSTOM` like 3. with caller function, file and line placed in front of message. Default `[$time] $seq $sev $func($file.$line): $msg` (or `[$time] $sev $func($file.$line): $msg` if sequence inactive)
  
  The following placeholders can be used:
  * `$time` the timestamp
  * `$seq` the sequence
  * `$sev` the severity
  * `$corr` the correlation id
  * `$msg` the message
  * `$func` the caller function
  * `$file` the caller file
  * `$line` the line at caller file
  * To use a specific position for custom values `$cust_k0` to place the key of the first env key and `$cust_v0` or `$cust_v0[s]` for a generic or string type value (the other formation verbs can be used also. Without `%` prefix. E.g. `$cust_v0[.2f]` for a float with precision of 2)
  * See section *Log environment values*

  It is still possible to the verb notation like at fmt package: See release documentation until version v1.2.x
* `JSON`: The records will be logged as *JSON*. It is possible to define key names, the time layout and if the custom value map should be a sub element or not. The keys of the custom value map will be used 1:1. The properties can be set via `TYPEWRITER_LOG_FORMATTER_PARAMETER_<x>` where `<x>` has to be replaced by the following values:
  1. `JSON_TIME_KEY` key of time. Default `time`
  2. `JSON_SEQUENCE_KEY` key of sequence. Default `sequence`
  3. `JSON_SEVERITY_KEY` key of severity. Default: `severity`
  4. `JSON_CORRELATION_KEY` key of correlationID. Default: `correlation`
  5. `JSON_MESSAGE_KEY` key of message. Default:  `message`
  6. `JSON_CUSTOM_VALUES_KEY` key of custom values if used as sub elements. Default: `custom`
  7. `JSON_CUSTOM_VALUES_SUB` indicator to add custom value map as sub element: Default: `false`
  8. `TIME_LAYOUT` time layout. Default value of `time.RFC3339`
  9. `SEQUENCE_ACTIVE` indicator whether to log the sequence number or not. Default `true`
  10. `SEVERITY_ANSI_COLORED` indicator whether to log the severity with an ansi colored escape (`\u001b` is used as escape code, `\033` is converted to unicode one by json marshaller). Default `false`
  11. `JSON_CALLER_FUNCTION_KEY` key of the caller function. Default: `caller`
  12. `JSON_CALLER_FILE_KEY` key of the caller file. Default: `file`
  13. `JSON_CALLER_LINE_KEY` key of the caller file line. Default: `line`

The default formatter is the delimiter one.

#### Caller and Callstack in error case

* The logging of the caller function, file and line can be activated by setting `true` at `TYPEWRITER_LOG_CALLER`. The default is `false`.
* A callstack is appended to the message if an argument of type `error` is passed to the `Error` or `Fatal` log-method variants.
It is possible to enable or disable this feature via `TYPEWRITER_LOG_WITH_ERROR_CALLSTACK` or the package variant `TYPEWRITER_PACKAGE_LOG_WITH_ERROR_CALLSTACK_`. The default is `true`.

#### Log environment values

To log pairs of environment names and their values, the configuration property `TYPEWRITER_LOG_FORMATTER_PARAMETER_ENV_NAMES` (or its package variant) can be set with a comma separated list of environment names.

* At delimiter-formatter the values will be passed in front of message
* These key value pairs will be passed to the template-formatter placed between message and the optional custom values. Default templates will be extended by `" [%s]: %v"` for each pair.
To use a specific position use `$env_k0` to place the key of the first env key and `$env_v0` or `$env_v0[s]` for a generic or string type value (the other formation verbs can be used also. Without `%` prefix. E.g. `$env_v0[.2f]` for a float with precision of 2)
* At json-formatter the key-values will be added 1:1

#### Context

The key, which is used to get the correlation id from `context.Context.Value(key)`, can be defined by setting `TYPEWRITER_CONTEXT_CORRELATION_ID_KEY`.
The default value is `correlationId`. If `context.Context.Value(key)` returns `nil`, a log statement without correlation id will be used.

#### Package specific configuration

Each configuration element can be declared package specific by replacing `TYPEWRITER` with `TYPEWRITER_PACKAGE` and adding an package identifier as postfix at environment variable names. The identifier is mapped to the package by setting the package name at `TYPEWRITER_PACKAGE_LOG_PACKAGE_<identifier>`. If the package name should be interpreted as a full qualified name, the variable `TYPEWRITER_PACKAGE_FULL_QUALIFIED` is to set with value `true`.

The table shows the corresponding variable names for the example package *logger*

| general                                        | package specific                                              |
|------------------------------------------------|---------------------------------------------------------------|
| `TYPEWRITER_LOG_LEVEL`                         | `TYPEWRITER_PACKAGE_LOG_LEVEL_LOGGER`                         |
| `TYPEWRITER_LOG_APPENDER_TYPE`                 | `TYPEWRITER_PACKAGE_LOG_APPENDER_TYPE_LOGGER`                 |
| `TYPEWRITER_LOG_APPENDER_FILE`                 | `TYPEWRITER_PACKAGE_LOG_APPENDER_FILE_LOGGER`                 |
| `TYPEWRITER_LOG_FORMATTER_TYPE`                | `TYPEWRITER_PACKAGE_LOG_FORMATTER_TYPE_LOGGER`                |
| `TYPEWRITER_LOG_FORMATTER_PARAMETER`           | `TYPEWRITER_PACKAGE_LOG_FORMATTER_PARAMETER_LOGGER`           |
| `TYPEWRITER_LOG_FORMATTER_PARAMETER_DELIMITER` | `TYPEWRITER_PACKAGE_LOG_FORMATTER_PARAMETER_LOGGER_DELIMITER` |

If `TYPEWRITER_PACKAGE_LOG_PACKAGE_<identifier>` is not defined but an other package specific element. The `identifier` in lower case will be used as package name instead.

#### Inheriting configuration parameters

By setting the property `TYPEWRITER_INHERIT_CONFIG` with a boolean value it is possible to activate inheriting general parameters at package specific appenders and formatters. By default this functionality is activated.
The package-specific appender must still define a target file and is not inherited.

### Custom appender and formatter

It is possible to register or deregister custom appender and formatter together with their configuration provider.

* To register a custom appender use `logger.RegisterAppenderWithConfig`, where to pass
  * the name of the appender to access it via property `TYPEWRITER_LOG_APPENDER_TYPE` and its package variant (You are not able to override the build in ones)
  * a slice of key prefixes for properties that you want to map to your configuration implementation (It will be used to filter values of environment or property file before passing them to your configuration constructor)
  * your constructor function for your implementation of the `appender.Appender` interface at [appender/appender.go](appender/appender.go)
  * your constructor function for your implementation of the corresponding `config.AppenderConfig` interface  at [config/appender_configuration.go](config/appender_configuration.go)
* To deregister a custom appender use `logger.DeregisterAppenderTogetherWithConfig`, where to pass the name of your appender (You are not able to remove the build in ones)
* To register a custom formatter use `logger.RegisterFormatterWithConfig`, where to pass
  * the name of the formatter to access it via property `TYPEWRITER_LOG_FORMATTER_TYPE` and its package variant (You are not able to override the build in ones)
  * a slice of key prefixes for properties that you want to map to your configuration implementation (It will be used to filter values of environment or property file before passing them to your configuration constructor)
  * your constructor function for your implementation of the `format.Formatter` interface at [format/formatter.go](format/formatter.go)
  * your constructor function for your implementation of the corresponding `config.FormatterConfig` interface at [config/formatter_configuration.go](config/formatter_configuration.go)
* To deregister a custom formatter use `logger.DeregisterFormatterTogetherWithConfig`, where to pass the name of your formatter (You are not able to remove the build in ones)

## Examples

* Examples are available at godoc [logger/example_test.go](logger/example_test.go)
* Some multi threading file appender test to verify renaming of log files [logger/test/integration_test.go](logger/test/integration_test.go)

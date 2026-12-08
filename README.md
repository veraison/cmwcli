# Concise Message Wrapper Command Line Interface

In this document we describe how to use CMW Command Line Interface tool `cmwcli` 

* [Supported Commands](#supported-commands) 
  * [Create](#create)

# Supported Commands
This section describes all the available commands supported by `cmwcli` tool

## Create

Use the `go main.go create` subcommand to create a CBOR-encoded CMW, passing in one or mulitple CBOR evidence files via the `--data` switch (or equivalently its `-d` shorthand):

`cmwcli create` can create both a CMW record, and a CMW collection. If only one CBOR evidence file is passed in, then a record will be created.
```
$ go run main.go create --data file.cbor
```
On success, you should see the contents of the CMW printed to stdout.
To save this CMW to a file, pass in the `--ouptut` flag:
```
$ go run main.go create --data file.cbor --ouput out.cbor
```

To create a CMW collection, each evidence file passed in requires a label. An optional __cmwc_t can also be added like so:
```
$ go run main.go craete --data file1.cbor --label "text/plain; charset=utf-8" --data file2.cbor --label "text/plain; charset=utf-8" --cmwc_t "https://example.com"
```
For more information, see: https://www.rfc-editor.org/info/rfc9999/#section-6


github.com/jdtangney/gedcom
==============================

[![Build Status](https://travis-ci.org/jdtangney/gedcom.svg?branch=master)](https://travis-ci.org/jdtangney/gedcom)
[![codecov](https://codecov.io/gh/jdtangney/gedcom/branch/master/graph/badge.svg)](https://codecov.io/gh/jdtangney/gedcom)
![GitHub release](https://img.shields.io/github/release/jdtangney/gedcom.svg)
[![Join the chat at https://gitter.im/gedcom-app/community](https://badges.gitter.im/gedcom-app/community.svg)](https://gitter.im/gedcom-app/community?utm_source=badge&utm_medium=badge&utm_campaign=pr-badge&utm_content=badge)
[![Maintainability](https://api.codeclimate.com/v1/badges/1a31841a6c25ca0e5c24/maintainability)](https://codeclimate.com/github/jdtangney/gedcom/maintainability)

---

`github.com/jdtangney/gedcom` is an advanced Go-style library and set of
command-line tools for dealing with
[GEDCOM files](https://en.wikipedia.org/wiki/GEDCOM).

You can download the latest binaries for macOS, Windows and Linux on the
[Releases page](https://github.com/jdtangney/gedcom/releases). This will not
require you to install Go or any other dependencies.

What Can It Do?
---------------

* **Decode and encode** GEDCOM files.

* **Traverse and manipulate** GEDCOM files with the provided API.

* A powerful **query language called
[gedcomq](https://godoc.org/github.com/jdtangney/gedcom/gedcomq)** lets you
query GEDCOM files with a CLI tool. It can output CSV, JSON and other GEDCOM
files.

* Render GEDCOM files as **fully static HTML websites**.

* **Compare GEDCOM files** from the same or different providers to find
differences using the very advanced and configurable tool:
`gedcom diff`.

* **Merge GEDCOM files** using the same advanced Compare algorithm with gedcomq.

Packages
--------

| Package              | Description |
| -------------------- | ----------- |
| [![GoDoc](https://godoc.org/github.com/jdtangney/gedcom?status.svg)](https://godoc.org/github.com/jdtangney/gedcom) <br/> `gedcom` | Package gedcom contains functionality for encoding, decoding, traversing, manipulating and comparing of GEDCOM data. |
| [![GoDoc](https://godoc.org/github.com/jdtangney/gedcom/q?status.svg)](https://godoc.org/github.com/jdtangney/gedcom/q) <br/> `gedcom/q` | Package q is the gedcomq parser and engine. |
| [![GoDoc](https://godoc.org/github.com/jdtangney/gedcom/gedcomq?status.svg)](https://godoc.org/github.com/jdtangney/gedcom/gedcomq) <br/> `gedcom/gedcomq` | Gedcomq is a command line tool and query language for GEDCOM files heavily inspired by [jq](https://stedolan.github.io/jq/), in name and syntax. |
| [![GoDoc](https://godoc.org/github.com/jdtangney/gedcom/html?status.svg)](https://godoc.org/github.com/jdtangney/gedcom/html) <br/> `gedcom/html` | Package html is shared HTML rendering components that are shared by the other packages. |
| [![GoDoc](https://godoc.org/github.com/jdtangney/gedcom/util?status.svg)](https://godoc.org/github.com/jdtangney/gedcom/util) <br/> `gedcom/util` | Package util contains shared functions used by several packages. |

## John's Mods

The error messages emitted when linting a file now follow a more formal pattern, with each message starting with the individual's name. This makes it more usable when there are a lot of errors.

To build, the app, do this:
```
cd ~/git/gedcom
go build -o ./bin/gedcom ./cmd/gedcom
ln -s ~/git/gedcom/bin/gedcom ~/bin/gedcom
```


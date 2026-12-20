# Lazy GO - easy and fast project base templating for golang.

Lazy GO is an simple go tamplating project via shell scripts.

You can easily bootstrap with this script:

- backend
- frontend
- docker
- database 

All fields includes easy build scripts.

## Getting started with lazygo

```sh
git clone https://github.com/ByCh4n-Group/lazygo.git
cd "lazygo"
sh lazygo.sh help
```

### Backend

```sh
sh lazygo.sh backend help
```

and the output will like this:
```
==== Arguments, parameters and variable definitions for lazygo.sh backend ====

    # Variables you can declare in "./conf.sh":
    TYPE    VAR               CURRENT
    ----    ---               -------
    path    BASE_BACKEND      backend
    string  BACKEND_TEMPLATE  gogf

    # Arguments and parameters
    NAME  DEFINITION
    ----  ----------
    init  init a project.
    list  list templates.
    help  show this helpfull text.

example usage:
    ~$ BASE_BACKEND=backend sh lazygo.sh backend init
```

## [LICENSE "MIT"](https://github.com/ByCh4n-Group/lazygo/blob/main/LICENSE)

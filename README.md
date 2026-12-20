# Lazy GO - easy and fast project base templating for golang.

Lazy GO is an simple go tamplating project via shell scripts.

You can easily bootstrap with this script:

- frontend
- backend
- docker
- database 

All fields includes easy build scripts.

## Getting started with lazygo

```sh
git clone https://github.com/ByCh4n-Group/lazygo.git
cd "lazygo"
sh lazygo.sh help
```

## The conf.sh

Easy configuration mechanism with simple shell variables, you just create a file named as `conf.sh` and type fields like:

```sh
BASE_FRONTEND="frontend"
BASE_BACKEND="backend"
BASE_DOCKER="docker"

## Backend specific.
BACKEND_PROJECT_NAME="project001"
BACKEND_TEMPLATE="gogf"

## Frontend specific.
FRONTEND_PROJECT_NAME="project001"
FRONTEND_TEMPLATE="purereact"
...
```

Also you can develop a logic like using dot(.) source, simple tree for this:
```
# Sample tree looks like:
.
|- ./conf.sh # <- entry point
|- ./conf/
   |- ./conf/backend.sh
   |- ./conf/frontend.sh
   |- ./conf/database.sh

# Context of ./conf.sh:
. ./conf/backend.sh
. ./conf/frontend.sh
. ./conf/database.sh
```

## Modules

Modules under the `scripts/module` directory, that every *.sh file is a module and you can like `sh lazygo.sh <module>` without all path name and .sh suffix. Also you can add your module.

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

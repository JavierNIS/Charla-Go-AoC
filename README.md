# Ejemplos de Go

Ejemplos cortos que acompañan a la charla de Go de la semana de lenguajes del ETSIIT Tech Club. La idea es que cada carpeta se pueda leer en un par de minutos y ejecutar con un solo comando, para que tengáis algo con lo que trastear antes de empezar el Advent of Code.

## Requisitos

Go 1.22 o superior. Lo podéis instalar desde https://go.dev/dl/ o con el gestor de paquetes de vuestra distro. Para comprobar que funciona:

```sh
go version
```

## Cómo usarlo

Desde la raíz del repo:

```sh
go run ./01-inferencia-tipos
go run ./02-structs-interfaces
go run ./03-goroutines
go run ./04-garbage-collector
go run ./05-toolchain 1 2 3
go test ./...
```

## Qué hay en cada carpeta

**01-inferencia-tipos.** Declarar con `var` y tipo explícito o dejar que `:=` lo deduzca. También enseña los valores cero (en Go ninguna variable empieza con basura) y que no hay conversiones implícitas entre tipos: si quieres pasar de `int` a `float64`, lo escribes tú. `%T` imprime el tipo que ha deducido el compilador.

**02-structs-interfaces.** No hay clases ni herencia. Hay structs con métodos, y un tipo cumple una interfaz simplemente por tener los métodos que pide, sin declarar nada. Así es como se consigue el polimorfismo.

**03-goroutines.** Diez tareas lentas lanzadas en paralelo con `go`, un `sync.WaitGroup` para esperar a que terminen y un canal para recoger los resultados. Tarda lo que tarda una sola tarea. La segunda parte lanza 100 000 goroutines a la vez para que veáis lo baratas que son: el runtime las reparte entre unos pocos hilos del sistema (los que marque `GOMAXPROCS`).

**04-garbage-collector.** Reserva un millón de nodos, deja de apuntar a ellos y el recolector libera la memoria. No hay `free` ni `delete`. La llamada a `runtime.GC()` solo está para ver el efecto en el momento, en código normal no la vais a necesitar.

**05-toolchain.** Un programa mínimo con sus tests (tabla de casos, que es lo habitual en Go) y un benchmark. Sirve para probar las herramientas que vienen con el lenguaje:

```sh
go run ./05-toolchain 1 2 tres 4   # compila y ejecuta
go build -o suma ./05-toolchain     # genera el binario
go test ./05-toolchain              # ejecuta los tests
go test -bench=. ./05-toolchain     # ejecuta el benchmark
go fmt ./...                        # formatea todo el código
go vet ./...                        # busca errores típicos
```

Si cambiáis el `%v` de la última línea de `main.go` por `%d` y pasáis `go vet`, veréis que lo detecta sin ejecutar nada.

Para ver que el binario está enlazado estáticamente:

```sh
CGO_ENABLED=0 go build -o suma ./05-toolchain
file suma
```

Ese binario lo podéis copiar a cualquier máquina Linux de la misma arquitectura y funciona sin instalar nada. Si el programa usa cgo (por ejemplo, algunos paquetes de red o de usuarios del sistema), por defecto puede acabar enlazado dinámicamente con la libc; con `CGO_ENABLED=0` os aseguráis de que no.

Para cruzar de plataforma basta con dos variables:

```sh
GOOS=windows GOARCH=amd64 go build ./05-toolchain
GOOS=linux GOARCH=arm64 go build ./05-toolchain
```

**06-plantilla-aoc.** Una plantilla para los problemas del Advent of Code: lee la entrada línea a línea, tiene `part1` y `part2` separadas y un test que comprueba el ejemplo del enunciado. El problema que resuelve es inventado, solo está para que veáis la estructura.

```sh
cd 06-plantilla-aoc
go run . example.txt   # con el ejemplo
go run .               # con vuestro input.txt
go test                # comprueba el ejemplo
```

Mi recomendación es copiar la carpeta para cada día, pegar el ejemplo del enunciado en `example.txt`, poner los resultados esperados en el test y no tocar `input.txt` hasta que el test pase.

## Crear vuestro propio módulo

```sh
mkdir aoc && cd aoc
go mod init aoc
go mod tidy   # añade o quita dependencias según lo que importe el código
```

## Sobre los inputs del Advent of Code

El creador del AoC pide que no se suban los inputs a repositorios públicos, por eso `input.txt` está en el `.gitignore`. El código sí lo podéis subir.

## Para seguir

El tutorial oficial (https://go.dev/doc/tutorial/) y el Tour of Go (https://go.dev/tour/) cubren todo lo que hace falta para el AoC. La documentación de la librería estándar está en https://pkg.go.dev/std y es bastante buena, así que cuando no sepáis cómo hacer algo, mirad ahí antes que en ningún otro sitio.

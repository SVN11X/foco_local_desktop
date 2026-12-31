[Read this page in English](README.en.md)

# FocoLocal Desktop

Un programa para Windows que pone un límite de tiempo a las páginas web que tú elijas.

![Tres pasos: eliges una página web, le pones un límite de tiempo y, cuando se acaba, aparece una pantalla de aviso.](docs/images/time-limit.es.svg)

## La idea en un minuto

Abres YouTube para descansar un momento. Cuando miras la hora, pasó una hora.

Con FocoLocal decides antes cuánto tiempo quieres darle:

1. **🌐 Elige.** Marca un sitio de la lista o escribe su dirección.
2. **⏱️ Limita.** Pon por ejemplo 30 minutos al día y guarda la regla.
3. **👀 Navega.** El tiempo corre mientras esa página está en primer plano.
4. **⛔ Para.** Al acabarse el tiempo, una pantalla de aviso ocupa el lugar de la página.

No pide cuenta, no usa extensiones del navegador y guarda tus datos en tu equipo.

Es una versión de prueba, la v0.3.3. Falta comprobar la interfaz más nueva en un Windows real. No sirve como control parental: se puede cerrar.

## Palabras que vas a encontrar

| Palabra | Qué significa |
| --- | --- |
| Regla | El límite que pones a una página. |
| Primer plano | La ventana que estás usando en este momento. |
| Barra de direcciones | La línea del navegador donde aparece la dirección de la página. |
| Compilar | Convertir el código en un programa que se puede abrir. |

## Inicio rápido

Todavía no hay una versión lista para descargar, así que se compila. Necesitas Windows 10 u 11, [Git](https://git-scm.com/downloads) y [Go](https://go.dev/dl/) 1.23 o superior, la herramienta que compila el programa. Escribe esto en PowerShell, la ventana de Windows donde se dan órdenes con texto:

```powershell
git clone https://github.com/SVN11X/foco_local_desktop.git FocoLocalDesktop
cd FocoLocalDesktop
go build -trimpath -ldflags='-s -w -H windowsgui' -o FocoLocal.exe ./cmd/focolocal
```

Si todo va bien, no aparece ningún mensaje y en la carpeta queda `FocoLocal.exe`. Ábrelo con doble clic. No necesita permisos de administrador. Se abre una ventana con cuatro vistas: Resumen, Explorar sitios, Crear regla y Preferencias.

**Cuidado:** al agotarse el tiempo, el programa reemplaza la pestaña. Puedes perder un formulario sin guardar. Esa opción se apaga en Preferencias.

## Un paso más: qué pasa por dentro

![FocoLocal lee la barra de direcciones del navegador, busca tu regla para ese sitio y suma el tiempo.](docs/images/how-it-works.es.svg)

FocoLocal pregunta a Windows qué dirección muestra la barra de direcciones. Usa para eso UI Automation, la función que permite a un programa leer las ventanas de otro. Después busca tu regla para ese sitio y suma el tiempo. No corta la red ni cierra programas.

Si no puede leer la dirección, no cuenta tiempo. Eso puede pasar con algunos navegadores o en ventanas privadas.

## Para profundizar

| Si quieres | Lee |
| --- | --- |
| Ver las funciones, los tipos de regla y los límites | [Referencia](docs/reference.md) |
| Saber por qué el contador no avanza | [Prueba guiada](docs/GUIA_PRUEBA_WINDOWS.md) |
| Saber qué datos guarda | [Privacidad](docs/PRIVACY.md) |
| Entender el código | [Arquitectura](docs/ARCHITECTURE.md) |
| Ver los cambios de cada versión | [Historial](CHANGELOG.md) |

## Contribuir

Lee la [guía para contribuir](CONTRIBUTING.md) antes de proponer un cambio.

## Licencia

El código usa la licencia [MIT](LICENSE), que permite usarlo y modificarlo. Las marcas pertenecen a sus dueños.

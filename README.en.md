[Lee esta página en español](README.md)

# FocoLocal Desktop

A Windows program that sets a time limit on the web pages you choose.

![Three steps: you choose a web page, you set a time limit for it and, when the time runs out, a notice screen appears.](docs/images/time-limit.en.svg)

## The idea in one minute

You open YouTube to rest for a moment. When you look at the clock, an hour has gone by.

With FocoLocal you decide beforehand how much time you want to give it:

1. **🌐 Choose.** Pick a site from the list or type its address.
2. **⏱️ Limit.** Set for example 30 minutes a day and save the rule.
3. **👀 Browse.** The time runs while that page is in the foreground.
4. **⛔ Stop.** When the time runs out, a notice screen takes the place of the page.

It asks for no account, uses no browser extensions and keeps your data on your computer.

It is a trial version, v0.3.3. The newest interface still has to be checked on a real Windows. It does not work as parental control: it can be closed.

## Words you will find

| Word | What it means |
| --- | --- |
| Rule | The limit you set on a page. |
| Foreground | The window you are using right now. |
| Address bar | The line of the browser where the address of the page appears. |
| Build | To turn the code into a program that you can open. |

## Quick start

There is no version ready to download yet, so you build it. You need Windows 10 or 11, [Git](https://git-scm.com/downloads) and [Go](https://go.dev/dl/) 1.23 or later, the tool that builds the program. Type this in PowerShell, the Windows window where you give orders with text:

```powershell
git clone https://github.com/SVN11X/foco_local_desktop.git FocoLocalDesktop
cd FocoLocalDesktop
go build -trimpath -ldflags='-s -w -H windowsgui' -o FocoLocal.exe ./cmd/focolocal
```

If all goes well, no message appears and `FocoLocal.exe` is in the folder. Open it with a double click. It needs no administrator permission. A window opens with four views, named in Spanish: Resumen (summary), Explorar sitios (explore sites), Crear regla (create rule) and Preferencias (settings).

**Careful:** when the time runs out, the program replaces the tab. You can lose a form that you did not save. That option can be turned off in Preferencias.

## One step further: what happens inside

![FocoLocal reads the address bar of the browser, looks for your rule for that site and adds up the time.](docs/images/how-it-works.en.svg)

FocoLocal asks Windows which address the address bar shows. It uses UI Automation for that, the function that lets a program read the windows of another one. Then it looks for your rule for that site and adds up the time. It does not cut the network or close programs.

If it cannot read the address, it counts no time. That can happen with some browsers or in private windows.

## Go deeper

The documents are in Spanish.

| If you want to | Read |
| --- | --- |
| See the functions, the kinds of rule and the limits | [Reference](docs/reference.md) |
| Know why the counter does not move | [Guided test](docs/GUIA_PRUEBA_WINDOWS.md) |
| Know what data it keeps | [Privacy](docs/PRIVACY.md) |
| Understand the code | [Architecture](docs/ARCHITECTURE.md) |
| See the changes of each version | [Changelog](CHANGELOG.md) |

## Contributing

Read the [contributing guide](CONTRIBUTING.md) before you propose a change.

## License

The code uses the [MIT](LICENSE) license, which allows using and changing it. The brands belong to their owners.

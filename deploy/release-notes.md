## Which file do I need?

| You have | Download | Then |
|---|---|---|
| Windows 10 or 11 | [miko-setup-windows-amd64.exe](https://github.com/irfnmzk/miko/releases/download/{tag}/miko-setup-windows-amd64.exe) | Open it. If Windows says "Windows protected your PC", choose More info, then Run anyway |
| Ubuntu, Debian, Linux Mint | [miko-desktop_{version}_amd64.deb](https://github.com/irfnmzk/miko/releases/download/{tag}/miko-desktop_{version}_amd64.deb) | `sudo apt install ./miko-desktop_{version}_amd64.deb` |
| Fedora, openSUSE | [miko-desktop-{version}.x86_64.rpm](https://github.com/irfnmzk/miko/releases/download/{tag}/miko-desktop-{version}.x86_64.rpm) | `sudo dnf install ./miko-desktop-{version}.x86_64.rpm` (openSUSE: `sudo zypper install …`) |
| Other Linux | [miko-desktop-linux-amd64.tar.gz](https://github.com/irfnmzk/miko/releases/download/{tag}/miko-desktop-linux-amd64.tar.gz) | Unpack it and run `miko-desktop` |
| An Android phone (alpha) | [miko-android.apk](https://github.com/irfnmzk/miko/releases/download/{tag}/miko-android.apk) | Open it on the phone and allow installing apps from your browser |
| A Linux server | [miko-linux-amd64.tar.gz](https://github.com/irfnmzk/miko/releases/download/{tag}/miko-linux-amd64.tar.gz) | Easier: the [install script or Docker](https://github.com/irfnmzk/miko#on-a-server) |

You don't need `miko-desktop-windows-amd64.exe` or `checksums.txt`: the app's built-in updater uses them.


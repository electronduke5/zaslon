**Установка и обновление**

Уже стоит Zaslon - нажмите «Обновить» в окне у значка или выполните `zaslon update`. Первая установка:

macOS и Linux:
```bash
curl -fsSL https://raw.githubusercontent.com/electronduke5/zaslon/main/scripts/install.sh | sh
```

Windows (PowerShell):
```powershell
irm https://raw.githubusercontent.com/electronduke5/zaslon/main/scripts/install.ps1 | iex
```

На Mac сборка не нотариована: если скачать zip через браузер, откройте Zaslon правым кликом → «Открыть». Команда выше ставит без этого предупреждения.

| Файл | Для чего |
|---|---|
| `Zaslon-macos.dmg` | macOS 13+, Apple Silicon и Intel: открыть и перетащить в «Программы» |
| `Zaslon-macos.zip` | то же приложение архивом (его скачивают install.sh и автообновление) |
| `zaslon-windows-amd64.exe` | Windows 10/11 x64 |
| `zaslon-windows-arm64.exe` | Windows на ARM |
| `zaslon-linux-*.tar.gz` | Linux x64 / ARM64 |
| `zaslon-extension.zip` | расширение для Chrome, Яндекс Браузера, Edge, Brave |
| `SHA256SUMS.txt` | контрольные суммы |

Zaslon - форк [Kordon](https://github.com/ef1m03/kordon) 1.2.2 под GPL-3.0. Название и логотип Kordon принадлежат Efimov Dev.

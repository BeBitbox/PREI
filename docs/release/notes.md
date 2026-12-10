## Installeren en testen

Download het bestand voor je toestel:

| Bestand | Voor |
|---|---|
| `prei-collector-windows-amd64.zip` | Windows op Intel/AMD (de meeste laptops) |
| `prei-collector-windows-arm64.zip` | Windows op ARM (bv. Snapdragon) |
| `prei-collector-macos-arm64.tar.gz` | Mac met Apple Silicon (M1 en later) |
| `prei-collector-macos-amd64.tar.gz` | Mac met Intel-processor |
| `prei-collector-linux-amd64.tar.gz` | Linux op Intel/AMD |
| `prei-collector-linux-arm64.tar.gz` | Linux op ARM |

Pak het bestand uit en start `prei-collector`. Je browser opent een statuspagina die toont of je anti-virus in orde is. **Er wordt niets verstuurd.**

- **Windows:** klik bij "Windows heeft uw pc beveiligd" op *Meer info* → *Toch uitvoeren*.
- **macOS:** voer eenmalig `xattr -d com.apple.quarantine prei-collector` uit in Terminal, of kies na een blokkering *Systeeminstellingen → Privacy en beveiliging → Toch openen*.
- **Linux:** start `./prei-collector` in een terminal.

Deze waarschuwingen verdwijnen zodra de programma's ondertekend worden.
Controleer de bestanden eventueel met `SHA256SUMS`.

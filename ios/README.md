# Finz for iOS / iPadOS

Universal SwiftUI app for Finz, a personal finance platform for India. Targets iOS 17+ and iPadOS 17+.

## Open in Xcode

```bash
cd ios
xcodegen generate
open Finz.xcodeproj
```

The committed `Finz.xcodeproj` is generated from `project.yml`. Bundle identifier: `dev.finz.app`.

## Simulator

Default backend URL is `http://127.0.0.1:8080`. Local HTTP is allowed so the Simulator can reach a backend on the Mac.

If the backend is unreachable, Finz falls back to mock data so every screen stays usable. Settings also has an explicit offline / mock preview toggle.

## Money and dates

- Amounts are integer minor units (paise for INR, cents for USD).
- Dates use `Asia/Kolkata`.
- The headline number is Safe-to-Spend. Brokerage holdings stay out of that figure.
- Settings can connect Zerodha, INDmoney, and Vested, refresh quotes/FX, import CSVs, and paste bank alerts.
- Shortcuts / Siri: **Quick Add Expense** and **Check Safe-to-Spend**.

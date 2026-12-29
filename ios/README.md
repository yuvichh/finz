# Finz for iOS / iPadOS

Universal SwiftUI app for Finz, a personal finance platform for India. Targets iOS 17+ and iPadOS 17+.

## Open in Xcode

```bash
cd ios
xcodegen generate
open Finz.xcodeproj
```

The committed `Finz.xcodeproj` is generated from `project.yml`. Bundle identifier: `dev.finz.app`.

## First launch

Enter your Finz server URL and API token, then test the connection. The token is stored in the Keychain.

- Simulator against a Mac backend: `http://127.0.0.1:8080`
- Physical device: the HTTPS URL of your hosted backend

If the server is unreachable, Finz shows an error. If a previous sync exists, it shows that snapshot marked with the sync time. Demo data is only used after you choose it.

Quick Add stores a `client_id` so a retry after a flaky connection does not create a second spend. Unsent spends stay on the device until the server accepts them.

## Install on your own device

1. Open `ios/Finz.xcodeproj` in Xcode.
2. Select the **Finz** target, then **Signing & Capabilities**.
3. Choose **your** Team. Do not rely on a team ID in this repo; none is hardcoded.
4. Connect the iPhone or iPad, select it as the run destination, and run. The app must be signed so the API token can be stored in the Keychain.
5. On the device, trust the developer certificate if iOS asks.
6. Point the app at your HTTPS server and paste the API token.

A free Apple ID can sign to a personal device for a limited time. A paid Apple Developer team is only needed if you want longer-lived installs or TestFlight.

## Money and dates

- Amounts are integer minor units (paise for INR, cents for USD).
- Dates use `Asia/Kolkata`.
- The headline number is Safe-to-Spend. Brokerage holdings stay out of that figure.
- Bank and cash balances are entered or checked in by you. Finz does not link bank accounts.
- Settings can connect Zerodha, INDmoney, and Vested, refresh quotes/FX, import CSVs, and paste bank alerts.
- Shortcuts / Siri: **Quick Add Expense** and **Check Safe-to-Spend**.

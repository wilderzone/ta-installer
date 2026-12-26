---
order: 4
---

# Updates


## v0.3.0 (beta)
_24th of December, 2026_

Features:
- Automatically apply TAMods when launching the game, if TAMods is installed. ([#46](https://github.com/wilderzone/ta-installer/pull/46))
- Retain the last three log files for each action, instead of just one. ([af28b88](https://github.com/wilderzone/ta-installer/commit/af28b8816fc6bda98e0c2d118ae5078b457199bd), [94da40f](https://github.com/wilderzone/ta-installer/commit/94da40ffa85b26c0ea555739cb8a0d05ef676210), [1f2007e](https://github.com/wilderzone/ta-installer/commit/1f2007e94df237f1707a0c0f71b9f731216bbc44), [3c37091](https://github.com/wilderzone/ta-installer/commit/3c37091c5ce2f76456cb9eb92d4af98e679ad28d))
- General improvements to manifest generation. ([c88819a](https://github.com/wilderzone/ta-installer/commit/c88819a6c0fce4b85b52ffdc0b716c73c0baa7f2))
- Support the `NO_COLOR` environment variable. ([da80982](https://github.com/wilderzone/ta-installer/commit/da809825dee6a1cc8af6625f6f0bd100b12fb316))
- Provide the option to remove the game's settings folder when uninstalling. ([#43](https://github.com/wilderzone/ta-installer/pull/43))
- Create structured documentation. ([#17](https://github.com/wilderzone/ta-installer/pull/17))
- Include a launch shortcut configured for the PUGs login server. ([c6be413](https://github.com/wilderzone/ta-installer/commit/c6be41393ce275562643a4533e995530dd61340b))
- Allow the login server address to be specified in the game's launch shortcut. ([2fb3877](https://github.com/wilderzone/ta-installer/commit/2fb3877cef475387f1c1f84a295fea6d9ce7dab9))

Fixes:
- Fix colour codes printing as text in the classic Windows console. ([3702668](https://github.com/wilderzone/ta-installer/commit/37026683f8d5992fbaa618bff177b0b8507d5f72))
- Disable the "Create Shortcuts" setting when an action is in-progress. ([4812afc](https://github.com/wilderzone/ta-installer/commit/4812afc9b6138a435d706f545bf9159f3e0809c8))
- Fix taskbar pinning. ([#38](https://github.com/wilderzone/ta-installer/pull/38))


## v0.2.0 (beta)
_19th of November, 2026_

Features:
- Show a warning if there isn't enough free disk space before attempting a download/install. ([#33](https://github.com/wilderzone/ta-installer/pull/33))
- Add the `.run` extension to the Linux GUI binary. ([#36](https://github.com/wilderzone/ta-installer/issues/36))

Fixes:
- Don't pass the `-abslog` parameter to the game. ([#32](https://github.com/wilderzone/ta-installer/issues/32))


## v0.1.0 (beta)
_28th of October, 2026_

Features:
- Initial application implementation.
- Initial UI design. 

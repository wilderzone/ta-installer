---
order: 4
---

# Updates


## v0.4.0 (beta)
_31st of December, 2026_

Features:
- Bundle the 3D models with the GUI application. ([#51](https://github.com/wilderzone/ta-installer/pull/51))
- Include both the installer and game version numbers in the registry's `DisplayVersion` field. ([481a2f9](https://github.com/wilderzone/ta-installer/commit/481a2f9d0ea858c9bf805e0f88d64d06802c918d))
- Add a `version` subcommand to the CLI. ([e7b3831](https://github.com/wilderzone/ta-installer/commit/e7b3831d63413a70ec15a7d7971f7a9b0ab26095))
- Show a spinner when loading the asset list. ([f878c3a](https://github.com/wilderzone/ta-installer/commit/f878c3ab6143b7418826f6bc6bbed96d182e28a9))
- Show the installer version in the GUI. ([7586cc4](https://github.com/wilderzone/ta-installer/commit/7586cc414cfbd8de0cd3860eb0c480b9d5f39143))

Fixes:
- Don't show "complete" in the GUI when an action actually failed. ([d5f8166](https://github.com/wilderzone/ta-installer/commit/d5f8166324dd22a41cc89c64a7686e1171ca4272))
- Prevent the GUI's progress bar getting stuck at 100% during long operations. ([985d7f1](https://github.com/wilderzone/ta-installer/commit/985d7f1159b9f91b53a19eb5ef599b7c68d00085))
- Fix time estimate formatting. ([5c08067](https://github.com/wilderzone/ta-installer/commit/5c080675aa629a28c8c2aa15fd49d8c61aed545b))
- Improve the robustness of file operations. ([01e4cac](https://github.com/wilderzone/ta-installer/commit/01e4cac9ae9ca9848b2f7a898a3bc533fc33a371), [8203234](https://github.com/wilderzone/ta-installer/commit/82032348a730f79b6f5f6bda11ddb5704d551966), [a9939cd](https://github.com/wilderzone/ta-installer/commit/a9939cd9e58f9d71811b0731fc87ea7647312f1f))
- Restore a missing compatibility layer or DirectX with `verify`. ([61b2af8](https://github.com/wilderzone/ta-installer/commit/61b2af81f03f3b639be2bdd8e78fee893556e407), [ad88d60](https://github.com/wilderzone/ta-installer/commit/ad88d60ff4b076a418cd8632945542ce2150ed50))
- Update the registry's `EstimatedSize` field after downloading an update. ([6edb760](https://github.com/wilderzone/ta-installer/commit/6edb7607e32a4e580929542df9e4277cdc696db7))
- Don't show "Installation verified" when a repair is declined, or when the installation utilities can't be repaired. ([1aedf25](https://github.com/wilderzone/ta-installer/commit/1aedf259c4d735eeb337c24f190a8d041a2243f2), [d61667e](https://github.com/wilderzone/ta-installer/commit/d61667eceeee009028e82ea3f176ad92247234c4))
- Keep the game registered with Windows when uninstalling only some of its assets. ([7200133](https://github.com/wilderzone/ta-installer/commit/7200133f1bf5777fc3bc70fd299c7b29c1a1de61))
- Include the `--name` option in the CLI's help message. ([78e4198](https://github.com/wilderzone/ta-installer/commit/78e4198c5fda04429de7cbddc90057a93e3b14c7))

Maintenance:
- Restructure the CLI's Go logic to achieve greater separation of concerns, less code duplication, and greater test coverage. ([#48](https://github.com/wilderzone/ta-installer/pull/48), [#53](https://github.com/wilderzone/ta-installer/pull/53), [#54](https://github.com/wilderzone/ta-installer/pull/54))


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

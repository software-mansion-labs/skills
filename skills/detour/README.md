# Detour Skills

Skills for [Detour](https://detour.swmansion.com) — the open-source deferred deep linking SDK by [Software Mansion](https://swmansion.com/).

Add these skills to give your AI coding agent accurate, up-to-date guidance for setting up and migrating to Detour across iOS, Android, React Native, and Flutter.

## Skills

### [detour-onboarding](./detour-onboarding/)

End-to-end onboarding for developers new to Detour. Covers:

| Phase | What it covers |
|-------|----------------|
| **Dashboard setup** | Account, organization, and app; where to find the App ID, the Publishable API Key, and the iOS and Android values |
| **SDK and links** | Installing and initializing the SDK, registering the Detour host for Universal Links and App Links, handling the link callback |
| **Analytics** | Automatic tracking, `logEvent` with predefined and custom event names, `logRetention` |
| **Testing** | Deferred link test with a new click per test, Universal Link and App Link checks, Android App Link verification |
| **Matching** | Deterministic and probabilistic matching and their limits, explained on request |

### [migrate-to-detour](./migrate-to-detour/)

Structural migration guide for teams switching from Branch or AppsFlyer to Detour. Covers:

| Topic | What it covers |
|-------|----------------|
| **Concept mapping** | How Branch / AppsFlyer concepts (deep link handlers, deferred links, event tracking) map to Detour equivalents |
| **Dashboard migration** | Fallback URL and app configuration in the Detour Dashboard, reusing values from the old provider |
| **Universal / App Links** | Swapping the verification domain from Branch/AppsFlyer to Detour |
| **SDK swap** | Replacing initialization and link handling callbacks with Detour equivalents |
| **Analytics migration** | Mapping Branch/AppsFlyer event names to Detour event names, custom names, and `logRetention` |
| **Cleanup** | Removing the old SDK, config keys, and link hosts after the user confirms |

## Platforms

Both skills provide platform-specific reference files for:

- **React Native** (Expo and bare workflow)
- **iOS** (native Swift)
- **Android** (native Kotlin / Java)
- **Flutter**

## Sources and environments

- The skills tell the agent to check every SDK symbol against the SDK installed in
  the project, and to read the matching Detour docs page as Markdown
  (`https://detour.swmansion.com/docs/<page>.md`) when it can fetch web pages.
- The reference files carry the code each step needs, so the skills also work
  without network access.
- Values that change between releases (matching weights and defaults, plan
  limits) are not copied into the skills. The skills link to the docs page instead.
- Dashboard steps are written for the user. An agent that can operate the user's
  browser may do them itself. The user still signs in, and the agent asks before
  it creates or saves anything and never handles the secret API key.

## Structure

```
detour/
├── detour-onboarding/
│   ├── SKILL.md
│   └── references/
│       ├── android.md
│       ├── flutter.md
│       ├── ios.md
│       └── react-native.md
└── migrate-to-detour/
    ├── SKILL.md
    └── references/
        ├── android.md
        ├── flutter.md
        ├── ios.md
        └── react-native.md
```

## Links

- [Detour documentation](https://detour.swmansion.com/docs)
- [Detour Dashboard](https://godetour.dev)
- [Software Mansion](https://swmansion.com)

---

> Branch and AppsFlyer are trademarks of their respective owners; used for identification and compatibility purposes only; no affiliation or endorsement.

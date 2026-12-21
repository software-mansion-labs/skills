---
name: fishjam
description: "Software Mansion's Fishjam — hosted WebRTC platform for video, audio, one-to-many livestreaming, and compositions. MUST USE before writing, reviewing, or debugging ANY code that talks to a Fishjam instance from a backend (Node, Python) or a client (React web, React Native / Expo, native Android, or native iOS). Routes to platform fundamentals and the right SDK sub-skill. Trigger on: 'Fishjam', 'fishjam.io', 'fishjam dashboard', 'Fishjam ID', 'management token', 'peer token', 'sandbox API', 'livestream room', '@fishjam-cloud/js-server-sdk', 'fishjam-server-sdk', '@fishjam-cloud/react-client', '@fishjam-cloud/react-native-client', '@fishjam-cloud/ts-client', 'io.fishjam.android.client', 'io.fishjam:android-client', 'fishjam-ios-client', 'FishjamClient', 'FishjamProvider', 'FishjamNotifier', 'FishjamAgent', 'createPeer', 'createRoom', 'createAgent', 'refreshPeerToken', 'webhook', 'gemini fishjam', 'vapi fishjam', 'fishjam expo plugin', 'Fishjam composition', 'CompositionClient', '@fishjam-cloud/composition'."
license: MIT
---

# Fishjam

Software Mansion's hosted WebRTC platform. Routes between platform fundamentals, the four SDKs, and compositions. Native Android (`io.fishjam:android-client`) and native iOS (`fishjam-ios-client`) are rows in the table below.

Read the **`references/platform/SKILL.md`** first for the domain model (rooms, peers, tracks, tokens, notifications). Then read the SDK sub-skill that matches what you're building. All sub-skills are in `references/`.

## Which sub-skill do I need?

| You are writing…                                                                  | Sub-skill                                                                                       |
| --------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| Anything Fishjam — start here for glossary, room types, auth, notifications, REST | `references/platform/SKILL.md`                                                                  |
| A Node.js / Express / Fastify / Hono backend                                      | `references/js-server-sdk/SKILL.md`                                                             |
| A Python / FastAPI / Flask backend                                                | `references/python-server-sdk/SKILL.md`                                                         |
| A React app in a browser                                                          | `references/react-client/SKILL.md`                                                              |
| A React Native / Expo app for iOS or Android                                      | `references/react-native-client/SKILL.md`                                                       |
| A native Android app (Kotlin, `io.fishjam:android-client`)                        | `references/android-client/SKILL.md`                                                            |
| A native iOS app (Swift, `fishjam-ios-client`)                                    | `references/ios-client/SKILL.md`                                                                |
| Vanilla TS / Svelte / Vue / web worker (non-React)                                | `references/react-client/SKILL.md` → `ts-client-escape.md` (drop to `@fishjam-cloud/ts-client`) |
| A composed stream: a call as a broadcast, restreaming, overlays, React templates  | `references/composition/SKILL.md`                                                               |
| Just calling REST directly (no SDK)                                               | `references/platform/rest-endpoints.md`                                                         |

A production Fishjam app always has **a backend (server SDK) + a client (client SDK)**. For prototyping you can skip the backend with the Sandbox API — see `references/platform/sandbox-vs-production.md`.

## Critical rules

- Management token **never** leaves the backend. If it leaks, regenerate it from the Dashboard.
- Peer tokens are valid for **24 hours from creation**. The token is consumed during the initial WS handshake; an established session keeps running on its own. If the peer hasn't connected yet or needs to _reconnect_ after 24h, call `refreshPeerToken` / `refresh_peer_token` to mint a new one.
- Sandbox API URLs are dev-only. Anyone holding one can create rooms on your account — never ship in a production client build.

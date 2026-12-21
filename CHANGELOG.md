# Changelog

All notable changes to tamesu are listed here, newest first. Versions follow [Semantic Versioning](https://semver.org/). Each new release is added at the top, with notes generated from the commit messages.

## [1.23.4](https://github.com/xavidop/tamesu/compare/v1.23.3...v1.23.4) (2026-12-21)


### Bug Fixes

* **deps:** bump agent-browser from 0.45.0 to 0.45.1 ([#85](https://github.com/xavidop/tamesu/issues/85)) ([0484119](https://github.com/xavidop/tamesu/commit/048411929a573b5b15744d88ea7d353d921351c3))

## [1.23.3](https://github.com/xavidop/tamesu/compare/v1.23.2...v1.23.3) (2026-12-10)


### Bug Fixes

* **deps:** bump agent-desktop from 1.4.0 to 1.4.1 ([#80](https://github.com/xavidop/tamesu/issues/80)) ([8067300](https://github.com/xavidop/tamesu/commit/8067300486725aba4d3d582ce8536398a72170c6))

## [1.23.2](https://github.com/xavidop/tamesu/compare/v1.23.1...v1.23.2) (2026-12-07)


### Bug Fixes

* **desktop:** launch apps with --headed, which agent-desktop 1.4.0 requires ([#76](https://github.com/xavidop/tamesu/issues/76)) ([dc75f74](https://github.com/xavidop/tamesu/commit/dc75f7406f73def61c594e758c97545ee5eb4083)), closes [vercel-labs/agent-desktop#529](https://github.com/vercel-labs/agent-desktop/issues/529)

## [1.23.1](https://github.com/xavidop/tamesu/compare/v1.23.0...v1.23.1) (2026-12-07)


### Bug Fixes

* **deps:** bump agent-browser from 0.44.0 to 0.45.0 ([#74](https://github.com/xavidop/tamesu/issues/74)) ([d1bbf86](https://github.com/xavidop/tamesu/commit/d1bbf86035a4ff498eaac2bc81e023b118b30cc2))
* **deps:** bump agent-desktop from 1.3.1 to 1.4.0 ([#75](https://github.com/xavidop/tamesu/issues/75)) ([5457d97](https://github.com/xavidop/tamesu/commit/5457d9752f4171ec63a6f53aac40aa38f8892924))

# [1.23.0](https://github.com/xavidop/tamesu/compare/v1.22.4...v1.23.0) (2026-12-02)


### Features

* **browser:** attach to a browser that runs already over CDP ([#73](https://github.com/xavidop/tamesu/issues/73)) ([aef8fbc](https://github.com/xavidop/tamesu/commit/aef8fbc7f05f4d8885f868e341bc34020a026776))

## [1.22.4](https://github.com/xavidop/tamesu/compare/v1.22.3...v1.22.4) (2026-12-01)


### Bug Fixes

* **examples:** run the sip stack on livekit-server 1.13 ([#72](https://github.com/xavidop/tamesu/issues/72)) ([70b8706](https://github.com/xavidop/tamesu/commit/70b87068d8e91d1b9ee15cd561484a0966f4018f)), closes [#70](https://github.com/xavidop/tamesu/issues/70)

## [1.22.3](https://github.com/xavidop/tamesu/compare/v1.22.2...v1.22.3) (2026-11-30)


### Bug Fixes

* **deps:** bump agent-browser from 0.43.0 to 0.44.0 ([#69](https://github.com/xavidop/tamesu/issues/69)) ([f09244a](https://github.com/xavidop/tamesu/commit/f09244a4f3019cc6d92998e9e0b97b7024547946))

## [1.22.2](https://github.com/xavidop/tamesu/compare/v1.22.1...v1.22.2) (2026-11-23)


### Bug Fixes

* **deps:** bump agent-browser from 0.42.0 to 0.43.0 ([#63](https://github.com/xavidop/tamesu/issues/63)) ([9716165](https://github.com/xavidop/tamesu/commit/9716165bca2604f48b0941e948c6f243626db460))
* **deps:** bump agent-desktop from 1.2.0 to 1.3.1 ([#64](https://github.com/xavidop/tamesu/issues/64)) ([d74f5bc](https://github.com/xavidop/tamesu/commit/d74f5bc4d0e7f35df3e5ab8c8f3631b60b490a33))

## [1.22.1](https://github.com/xavidop/tamesu/compare/v1.22.0...v1.22.1) (2026-11-17)


### Bug Fixes

* **deps:** require mamori's providers by version ([#62](https://github.com/xavidop/tamesu/issues/62)) ([2413f41](https://github.com/xavidop/tamesu/commit/2413f41d71b50ba50a84512923e82d033f96bdda))

# [1.22.0](https://github.com/xavidop/tamesu/compare/v1.21.0...v1.22.0) (2026-11-17)


### Features

* drive web pages with agent-browser and desktop apps with agent-desktop ([#59](https://github.com/xavidop/tamesu/issues/59)) ([1177d57](https://github.com/xavidop/tamesu/commit/1177d572d6735251ee705f0f3af13faf59bee689)), closes [vercel-labs/agent-desktop#529](https://github.com/vercel-labs/agent-desktop/issues/529)

# [1.21.0](https://github.com/xavidop/tamesu/compare/v1.20.2...v1.21.0) (2026-11-13)


### Bug Fixes

* **config:** validate browser.engine ([871ed69](https://github.com/xavidop/tamesu/commit/871ed69ef8255774f920cb4c73323c8c582020b0))


### Features

* **browser:** give refs to clickable elements and to the elements of iframes ([ba63063](https://github.com/xavidop/tamesu/commit/ba6306308d209442b388d75945e818c812a47381))

## [1.20.2](https://github.com/xavidop/tamesu/compare/v1.20.1...v1.20.2) (2026-11-13)


### Bug Fixes

* apply project vars to suites, hooks and secret refs ([5d8816c](https://github.com/xavidop/tamesu/commit/5d8816c29a5dcd10101b6c20b721102f5899932f))
* **examples:** pass the generation config to Genkit as a map ([65ce2ae](https://github.com/xavidop/tamesu/commit/65ce2ae52ec99bb76925f511295c86169b0ccd92))
* use the real metric name turn_latency_ms_p95 in the scaffold and docs ([9abf025](https://github.com/xavidop/tamesu/commit/9abf0255d7ed8b98cfd1606c00758b357a7d267e))

## [1.20.1](https://github.com/xavidop/tamesu/compare/v1.20.0...v1.20.1) (2026-11-09)


### Bug Fixes

* **simulator:** show the simulated user the conversation ([1c001f4](https://github.com/xavidop/tamesu/commit/1c001f4557030d7964106970f761fa3a1ee02db9))

# [1.20.0](https://github.com/xavidop/tamesu/compare/v1.19.1...v1.20.0) (2026-11-06)


### Features

* **speech:** transcribe the agent's audio as it arrives ([a1b064c](https://github.com/xavidop/tamesu/commit/a1b064c86c1d55987d51d47015396e9b797dd02a))

## [1.19.1](https://github.com/xavidop/tamesu/compare/v1.19.0...v1.19.1) (2026-11-06)


### Bug Fixes

* **mcp:** refuse server redirects so configured headers never leave the host ([c266025](https://github.com/xavidop/tamesu/commit/c266025987632854af22dfbf621c64af1a167efe))

# [1.19.0](https://github.com/xavidop/tamesu/compare/v1.18.0...v1.19.0) (2026-11-05)


### Features

* **llm:** speech plugins for OpenAI, Azure, AssemblyAI, Rime, Google Cloud, Speechmatics and Gladia ([a66c1bb](https://github.com/xavidop/tamesu/commit/a66c1bb7718baf283636f4a7cfabc56380162cfe))

# [1.18.0](https://github.com/xavidop/tamesu/compare/v1.17.1...v1.18.0) (2026-11-05)


### Features

* **cli:** colour every command's output ([85c93bf](https://github.com/xavidop/tamesu/commit/85c93bf053926e4ebc6162ca5654eacd530543bf))
* **cli:** colour the help screen and the version line ([b0148b4](https://github.com/xavidop/tamesu/commit/b0148b42e92bb1303617267bff2730a50600f1b9))

## [1.17.1](https://github.com/xavidop/tamesu/compare/v1.17.0...v1.17.1) (2026-11-05)


### Bug Fixes

* **a2a:** a pushed task is returned as submitted, never as already finished ([e5a4831](https://github.com/xavidop/tamesu/commit/e5a4831d4911b9481f9573db8f825222337a4456))

# [1.17.0](https://github.com/xavidop/tamesu/compare/v1.16.0...v1.17.0) (2026-11-05)


### Features

* **cli:** colours in the console, with --color auto|always|never ([4b21fe2](https://github.com/xavidop/tamesu/commit/4b21fe2e4e6b677937a150a51c66e0f711aa893a))

# [1.16.0](https://github.com/xavidop/tamesu/compare/v1.15.1...v1.16.0) (2026-11-05)


### Features

* **a2a:** every binding, push notifications, resubscribe, the extended card and user files ([928afe2](https://github.com/xavidop/tamesu/commit/928afe295f92076638396c9b56ae19951b58f4b3))

## [1.15.1](https://github.com/xavidop/tamesu/compare/v1.15.0...v1.15.1) (2026-11-05)


### Bug Fixes

* **a2aserver:** record a forwarded delegation before the client can see the end of the reply ([980b113](https://github.com/xavidop/tamesu/commit/980b11368a9b576539fac8e976fe448a4331ff16))

# [1.15.0](https://github.com/xavidop/tamesu/compare/v1.14.0...v1.15.0) (2026-11-05)


### Features

* **a2a:** remote agents, a counterpart agent and a recording proxy ([f8efc7e](https://github.com/xavidop/tamesu/commit/f8efc7e7288976eb75c9f7999118c2ceda942daf))

# [1.14.0](https://github.com/xavidop/tamesu/compare/v1.13.0...v1.14.0) (2026-11-05)


### Features

* **report:** a sarif reporter for the security tab, and file/line in junit.xml ([d3b5cdb](https://github.com/xavidop/tamesu/commit/d3b5cdbe11f6ccce818a7167bc0e0b52e1380e4f))

# [1.13.0](https://github.com/xavidop/tamesu/compare/v1.12.0...v1.13.0) (2026-11-05)


### Features

* **rest,livekit:** socket.io, handshake steps, session.open everywhere, a LiveKit token ([d6f6cfd](https://github.com/xavidop/tamesu/commit/d6f6cfd8dc372ac47fc2797076cd9225e0a53af8))

# [1.12.0](https://github.com/xavidop/tamesu/compare/v1.11.0...v1.12.0) (2026-11-04)


### Features

* **voice:** a target for any websocket that carries audio ([00fa1c4](https://github.com/xavidop/tamesu/commit/00fa1c4539964b198b6b5a1191725de742b768fa))

# [1.11.0](https://github.com/xavidop/tamesu/compare/v1.10.0...v1.11.0) (2026-11-04)


### Features

* **a2a:** a target for agents speaking the Agent2Agent protocol ([e9c18d6](https://github.com/xavidop/tamesu/commit/e9c18d6e4197563a5fe2efc6291c9cb7a72dc750))

# [1.10.0](https://github.com/xavidop/tamesu/compare/v1.9.0...v1.10.0) (2026-11-04)


### Features

* **rest:** read replies that arrive somewhere else ([264760d](https://github.com/xavidop/tamesu/commit/264760d8a2eb8510b83cc229a999784ddd2624a8))

# [1.9.0](https://github.com/xavidop/tamesu/compare/v1.8.0...v1.9.0) (2026-11-04)


### Features

* capture a value by describing it ([cca0cc3](https://github.com/xavidop/tamesu/commit/cca0cc3d8eb98b7696bbea4b503576e5283ab67c))

# [1.8.0](https://github.com/xavidop/tamesu/compare/v1.7.0...v1.8.0) (2026-11-04)


### Features

* RAG grounding checks, an MCP server target and suite linting ([bafd880](https://github.com/xavidop/tamesu/commit/bafd880efeb6d40874ef71f74e0db2e6bb019135))

# [1.7.0](https://github.com/xavidop/tamesu/compare/v1.6.0...v1.7.0) (2026-11-04)


### Features

* red-team playbooks, backend state assertions, handoff testing, environments and tool result fuzzing ([2077182](https://github.com/xavidop/tamesu/commit/2077182e276d02c535dd4bb355fde2c768a3d475))

# [1.6.0](https://github.com/xavidop/tamesu/compare/v1.5.0...v1.6.0) (2026-11-03)


### Features

* **llm:** Cartesia and Soniox speech plugins ([87bed88](https://github.com/xavidop/tamesu/commit/87bed88a430c1c207621e1c31806fafc8bf80e07))

# [1.5.0](https://github.com/xavidop/tamesu/compare/v1.4.0...v1.5.0) (2026-11-03)


### Features

* matrix runs, coverage, cost estimate, importers, languages, adversarial persona, barge-in and docs illustrations ([47efa09](https://github.com/xavidop/tamesu/commit/47efa09dfe79a375dc9d570497cf1e0dbb85f9f5))

# [1.4.0](https://github.com/xavidop/tamesu/compare/v1.3.0...v1.4.0) (2026-11-03)


### Features

* tool argument schemas, similar_to assertions and transport retries ([fc73d68](https://github.com/xavidop/tamesu/commit/fc73d6820e94286c6ffca9cc012053ed9bc10aa0))

# [1.3.0](https://github.com/xavidop/tamesu/compare/v1.2.0...v1.3.0) (2026-11-03)


### Features

* **llm:** retry model calls and fall back to other models ([86f1a6e](https://github.com/xavidop/tamesu/commit/86f1a6ed09ec1b42063ae44a47728f395537157f))

# [1.2.0](https://github.com/xavidop/tamesu/compare/v1.1.0...v1.2.0) (2026-11-03)


### Features

* **browser:** port the browser target to chromedp 0.21 ([082d13c](https://github.com/xavidop/tamesu/commit/082d13cc68353e44f8013a4ab2b811179384cbd8))
* **model:** the model target, a system prompt and tools tested directly against a model ([fb2f34e](https://github.com/xavidop/tamesu/commit/fb2f34e59a9eccc100e14d30535dff103387d7e2))
* **twilio:** the Twilio Media Streams target ([134a7ad](https://github.com/xavidop/tamesu/commit/134a7ad492e13aa3211cac09b920407dbbeb45c1))

# [1.1.0](https://github.com/xavidop/tamesu/compare/v1.0.1...v1.1.0) (2026-11-03)


### Features

* **release:** Sigstore signatures for checksums.txt and the Docker image ([22c110c](https://github.com/xavidop/tamesu/commit/22c110c71ba8c7c846439864cea4c8dbd5a3706c))
* tamesu merge and tamesu history, with a history section in the HTML report ([847a4ff](https://github.com/xavidop/tamesu/commit/847a4ff8a4e1cdd5a12a3e54913f14f7ce665f57))

## [1.0.1](https://github.com/xavidop/tamesu/compare/v1.0.0...v1.0.1) (2026-11-02)


### Bug Fixes

* close websockets once, x/net 0.60 in the livekit example, completions hook through bash ([938743c](https://github.com/xavidop/tamesu/commit/938743c75a8d7825339e717b31fc2dc56bc65e5d))
* **deps:** go-jose 4.1.6 for the JWK and JSON parsing advisories ([c9f6a14](https://github.com/xavidop/tamesu/commit/c9f6a1491dcfeebb0eed9b2ebcc731e56c8b1944))

# 1.0.0 (2026-11-02)


### Bug Fixes

* **browser:** draw every recording frame onto one canvas ([cfd0d4d](https://github.com/xavidop/tamesu/commit/cfd0d4db30e0e7c0e855f9ca3eb1335b075c17b6))
* **cache:** write llm replay and action cache entries atomically ([8c47abd](https://github.com/xavidop/tamesu/commit/8c47abda01facf5fe84f4f95a15a75ae89beb73c))
* **ci:** libopus for govulncheck, absolute snapshot path in the release smoke test, doctor on the scaffold ([6e971de](https://github.com/xavidop/tamesu/commit/6e971def97bf0acaad985404d95974cc9570810e))
* **examples:** give the sip-ivr Asterisk its prompts ([c1a4933](https://github.com/xavidop/tamesu/commit/c1a4933419979ef4ef18c708159af184537de4f7))
* **llm:** strict output schemas for OpenAI models ([6013a9e](https://github.com/xavidop/tamesu/commit/6013a9e56139118a91b34d588ea403e44be988c0))
* **llm:** use the typed action constructors Genkit recommends ([ecc14cf](https://github.com/xavidop/tamesu/commit/ecc14cf202f79a0dcf77d76918910ea95a8934b5))
* **realtime:** simplify the cancelled-status check (lint) ([bea537b](https://github.com/xavidop/tamesu/commit/bea537b889d610a63083eb8f432782cac4248a39))
* **report:** check the error returns the linter flagged ([5941d0d](https://github.com/xavidop/tamesu/commit/5941d0d207b2c9b4dc56540b70c846d4f7215110))
* **secrets:** resolve the LiveKit credentials for sip tests ([69fe121](https://github.com/xavidop/tamesu/commit/69fe1214b5d714e38f32e4ef6e4e802e5d6bced9))


### Features

* **assert:** golden transcripts and reference answers ([f7cf644](https://github.com/xavidop/tamesu/commit/f7cf64488d66f1e7a52e5d3c6f4beb9ce0a07bc7))
* **assert:** red-team packs and not_regex ([1f5a20a](https://github.com/xavidop/tamesu/commit/1f5a20a84098bba0d1915d5bbf91376d7e4df5db))
* **assert:** tool_sequence ([f64e2b0](https://github.com/xavidop/tamesu/commit/f64e2b06f10d0a98bd28b1325d7a2d4d2d77de87))
* **audio:** audio module: PCM, WAV, energy and Silero VAD, noise, G.711, line simulation, Opus ([b2b8622](https://github.com/xavidop/tamesu/commit/b2b8622c6f9bd3bbbfd82c9682c799eb32671333))
* **browser:** network mocks, accessibility and visual checks ([d4a4fea](https://github.com/xavidop/tamesu/commit/d4a4feaa27e88777b96cecfcc16686e14f43bf37))
* **browser:** record the session as a video next to the screenshots ([206729a](https://github.com/xavidop/tamesu/commit/206729a74a9a443ab384c975062666a5ad5a91b5))
* **browser:** the action cache with --replay and --update-cache ([8d9b0ea](https://github.com/xavidop/tamesu/commit/8d9b0ea9358b2ae0fc52ee30f284a466dd6b035c))
* **browser:** the browser target: chromedp driver, the browser agent with Genkit tools, expect checks, deterministic actions, screenshots and HAR ([202c712](https://github.com/xavidop/tamesu/commit/202c71264c624517da6c7056b04639f322083693))
* **cli,docs:** tamesu sip setup, the sip doctor check and allowed-numbers guard, the Asterisk phone example ([81e18a8](https://github.com/xavidop/tamesu/commit/81e18a88fc49a4514bcfd626fa4a353783b9b8db))
* **cli:** cobra root with version, validate, list, init and doctor ([1522b29](https://github.com/xavidop/tamesu/commit/1522b29eca275110f55c579e8ba1b26eada51131))
* **cli:** tamesu mcp serves the tamesu tools to coding agents over stdio ([68bf160](https://github.com/xavidop/tamesu/commit/68bf16052586717386e749eb7abd34eceb9d1960))
* **cli:** tamesu record browser and tamesu generate ([d65e6fb](https://github.com/xavidop/tamesu/commit/d65e6fb5925c7f0d7ec2ad95cc1217085ddbe186))
* **cli:** tamesu run wired to the llm provider and the rest target, with the doctor models check ([ea6c80f](https://github.com/xavidop/tamesu/commit/ea6c80f99d50811b6ba83ce231921e402a30f389))
* **cmd:** tamesu binary with the mamori cloud secret providers ([d4737e6](https://github.com/xavidop/tamesu/commit/d4737e64d82abdc5289d48bedd101ae16cbd1846))
* **config:** env interpolation and template rendering ([23cedad](https://github.com/xavidop/tamesu/commit/23cedad42d6ba8b44d1ba42c209767b1e3252034))
* **config:** parameterised tests ([88bf746](https://github.com/xavidop/tamesu/commit/88bf746d6a342158a30797055342c69d46b6a923))
* **config:** suite and project types with generated JSON Schema ([7b92410](https://github.com/xavidop/tamesu/commit/7b92410f5d8f0d3c413c2bed68f59d40105a621f))
* **config:** suite loading with line-numbered validation ([47e3727](https://github.com/xavidop/tamesu/commit/47e3727b8eaf079b5f2a62922bdd7d234bc5517e))
* **config:** suite-wide assertions and SLOs ([4e95660](https://github.com/xavidop/tamesu/commit/4e9566018bfa22b7ea1d6fc6b2c40169c6935653))
* **examples:** Genkit rest-agent with scripted and broken modes, and the end-to-end integration script ([955aa55](https://github.com/xavidop/tamesu/commit/955aa55d3aa1813c73f51f75ecce7822491488d2))
* **grpc:** a generic gRPC turn API target ([1d3fe7f](https://github.com/xavidop/tamesu/commit/1d3fe7fbbb51ab6cb8c3b433d58aaeb688f4f8a8))
* import recorded conversations and calibrate the judge ([b1cfc85](https://github.com/xavidop/tamesu/commit/b1cfc85c69b6907f66e0431de3a51a858c1e5212))
* **livekit:** audio mode: TTS in, VAD and STT out, interruptions, noise, line simulation, stereo WAV ([4996bf2](https://github.com/xavidop/tamesu/commit/4996bf230b2f2a4e41303420bc02265f5c4213af))
* **livekit:** call hooks for the sip target: CallControl, sip.callStatus events and metrics, DTMF relay, dead calls ([61afd59](https://github.com/xavidop/tamesu/commit/61afd59184aa082f7d0a7a92e77dbf302511a2f5))
* **livekit:** LiveKit target in text mode with the example agent, doctor check and integration stage ([b71cac1](https://github.com/xavidop/tamesu/commit/b71cac18dafed5a0b86ac1dc85906b2b2216f1a0))
* **llm:** Genkit client with simulator and judge flows, evaluators, pricing and the llmfake provider ([de40f5d](https://github.com/xavidop/tamesu/commit/de40f5d22b03f52da0f3a12451736687cfc4925c))
* **llm:** simulator and judge replay ([a8f5d0a](https://github.com/xavidop/tamesu/commit/a8f5d0a44b22406272592207a74913fb1acac9b0))
* **llm:** speech through Genkit: synthesize/transcribe flows, Deepgram and ElevenLabs plugins, fake tts/stt ([70b59e2](https://github.com/xavidop/tamesu/commit/70b59e29b24f2d99ee5232975c26abf9718e3b39))
* **mcp:** bearer token for the HTTP server ([5f07bee](https://github.com/xavidop/tamesu/commit/5f07bee5eebd004bdfecdaf92458a20214fd1d68))
* **mcp:** serve over HTTP and expose run directories as resources ([d11f808](https://github.com/xavidop/tamesu/commit/d11f808d2667f42d90afd4b803ccee9b133ec59b))
* **persona:** scenario scripts: say, dtmf and wait_for steps before the free conversation ([e15ad61](https://github.com/xavidop/tamesu/commit/e15ad619ab3f778e77965b6896607a5d2c20f96c))
* **pipecat:** a target for Pipecat's websocket transport ([5e146c0](https://github.com/xavidop/tamesu/commit/5e146c0a127abbf43687ca667f77afd740f430a1))
* public root package with target, assert and metrics contracts ([954bb87](https://github.com/xavidop/tamesu/commit/954bb87300b06b7cdcedd72632a4616b0dd40fdc))
* quarantine known-flaky tests ([e6315ec](https://github.com/xavidop/tamesu/commit/e6315eccc6f61ee7ec009ba0e235e7b7193e4e17))
* **realtime:** answer function calls, interrupt in audio mode, decode G.711 ([d130235](https://github.com/xavidop/tamesu/commit/d130235f961ea19a5d7053c2c74914ca7db1b46c))
* **realtime:** the realtime target for the OpenAI Realtime protocol ([4439629](https://github.com/xavidop/tamesu/commit/4439629e332e6414ad78ed2623b79b0f661ab873))
* **redact:** secret redaction for logs and artifacts ([08e0423](https://github.com/xavidop/tamesu/commit/08e0423446f32b39b8b018409bed21a370ecbb65))
* **report:** github, markdown and slack reporters ([f522c29](https://github.com/xavidop/tamesu/commit/f522c298ad714d810081db6f3bc6ac08b7ca8fb1))
* **report:** latency histogram for load mode ([0aca149](https://github.com/xavidop/tamesu/commit/0aca1493236ed1d617184b1be93dc5e5c1c2e18c))
* **report:** regression against a baseline ([ec0011e](https://github.com/xavidop/tamesu/commit/ec0011e7afed20418a6723a59c9db569a2704ec7))
* **report:** the HTML report and tamesu report ([b717032](https://github.com/xavidop/tamesu/commit/b717032d6c48837907e592ded3a57624f88af2f2))
* **rest:** REST target with JSON and SSE turns, plus the targettest conformance suite ([e31ed95](https://github.com/xavidop/tamesu/commit/e31ed95bb468c7dd16fdac7052047855ec7c98b3))
* **rest:** websocket streaming with request.open, response.turn_done and response.idle ([47ed6a0](https://github.com/xavidop/tamesu/commit/47ed6a05a94c8aaa4d6ebf9996e80f297054782f))
* **run:** CI sharding and --fail-fast, with examples for import and calibrate ([0f28045](https://github.com/xavidop/tamesu/commit/0f2804513d0407b77a6f0c49010d0885a3f480ce))
* **run:** labels on every run ([951fc1c](https://github.com/xavidop/tamesu/commit/951fc1c85a57fc5b76974d4bd000f9186a87c6e2))
* **runner:** cap concurrent runs per target type (livekit rooms, sip calls) ([9262001](https://github.com/xavidop/tamesu/commit/9262001367da3a3a842b96b5d1e8672a885ff4af))
* **runner:** capture values across turns ([4404599](https://github.com/xavidop/tamesu/commit/44045994ef35964676220e4cd9732be178c08f93))
* **runner:** load mode with --load and --load-duration ([dcfe4e0](https://github.com/xavidop/tamesu/commit/dcfe4e02be4164f045a568e5ef0d01541df1d708))
* **runner:** persona loop, runner with repeats, retries, timeouts and budgets, built-in assertions and console/json/junit reporters ([784dd70](https://github.com/xavidop/tamesu/commit/784dd70ca213650154434b26227b8ea4a3732e23))
* **runner:** setup and teardown hooks ([ce4c984](https://github.com/xavidop/tamesu/commit/ce4c98482839dc3a9646d6b15bbcdb886a519c58))
* **secrets:** resolve declared secrets once per run through mamori ([b2bf127](https://github.com/xavidop/tamesu/commit/b2bf1275e9ced8277a19fa6ff8c83715a29d4a3f))
* **sip:** the phone target: outbound dialing and inbound triggers through LiveKit SIP, allowed-numbers guard, idempotent setup ([3824764](https://github.com/xavidop/tamesu/commit/38247647882fd0a1ec31846c682039fabf033ad7))
* **vad:** load onnxruntime from the usual places and ship Silero in the full build ([4071137](https://github.com/xavidop/tamesu/commit/40711375389b2752bd244854338204b430e21ab8))

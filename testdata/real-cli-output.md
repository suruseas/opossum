# 実 `container` CLI 出力リファレンス（fake シム同期用）

opossum が出力を**パースする**コマンドについて、実 `container` / macOS 26 で採取した
stdout+stderr と exit code の golden。`testdata/fake-container.sh` はこれに合わせて出力を
返し、`internal/runtime/runtime_test.go` の忠実性 eval はこの文字列を各パーサに流して
整合を確認する。**CLI 更新時はここを再採取して同期すること。**

**Last verified: 2026-12-18 / `container CLI version 1.8.0` (Homebrew formula `1.8.0`), macOS 27.2.1 only.**
The commands the parsers read were re-captured on 1.8.0 with the same script as for 1.7.1 (raw output in
`~/opossum-dogfood/results/v180-recapture/`), and compared with the 1.7.1 files. The sections below were not
rewritten; what changed is listed here.

**What changed from 1.7.1 to 1.8.0, in the captures:**
- Of the 80 files both have, none changed exit code. In the JSON of `ls -a`, `inspect`, `network ls`,
  `network inspect`, `image inspect`, `system status` and `stats` no key is gone and none is new.
- `paths.installRoot` in `system status` is `/opt/homebrew/`, where 1.7.1 named its Cellar directory. opossum does
  not read it.
- The two captures of `system status` with the service stopped were not taken again.
- Still no exit code for a stopped container in `inspect` or `ls -a`.
- `make real-conformance` passes (3 tests).

**Measured on 1.8.0 outside the captures** (`~/opossum-dogfood/results/v180-wordings/`)**:**
- `-p` takes port 1, on either side and at the start of a range (`1:47999`, `1-2:47999-48000`, `48000:1`), which
  1.5.0 refused. 0 is still refused in the same words, however it is spelled (`0:0`, `5-6:0`, `7:00`, `7:+0`). `1-2:5` is now refused for its counts. The fakes say the same.
- `network create --subnet` of a range that is not private (`203.0.113.0/24`, `100.64.0.0/24`, `172.15.255.0/24`, `172.32.0.0/24`,
  `192.169.5.0/24`) or is smaller than /30 (`10.99.99.0/31`, `10.99.99.0/32`) fails after 20 s, rc 1, with ``Error: the helper for network <name> did not become
  ready within 20.0 seconds, it may have exited, check `container system logs` ``. No network is left, and the
  name can be used again at once. A label it refuses is said first. `10.97.0.0/24`, `172.16.0.0/30`, `172.20.0.0/24`,
  `172.31.255.0/24` and `192.168.199.0/24` are taken. Its source has a second wording, for a helper that ended sooner
  (`exited before it was ready`), which was not reached. What 1.7.1 does with these was not measured. The fakes say the error,
  without the wait.
- `container run --rm` returns before its container is gone: 12 of 20 runs of the same name made at once after it were
  refused with `container with id <name> already exists`, and the name was free within about 0.7 s. Whether 1.7.1 does
  the same was not measured. The volume and the network of such a container could be deleted at once (20 of 20 each).
  With a `delete --force` of the name between the two runs, as opossum makes before it seeds a volume, none of 40 was
  refused; in 37 of them the container was already gone when the delete asked. The fakes free the name at once.
- The wordings OPSM-412, OPSM-502, OPSM-217, OPSM-103 and OPSM-107 read are as on 1.7.1
  (`error-wordings/diagnostics-180.txt`). OPSM-201's was not reached, for the same reason as then.
- `container stop` of a process that ignores TERM took 5.45 s (5.19 s on 1.7.1), one run.
- `hello`, `demo` (`examples/compose.yaml`), `app-stack` and `mcp-stack` ran `config → up → ps → logs → down -v`
  with every step exiting 0 (`~/opossum-dogfood/sprint-1218/`; `demo` failed first, because the run had copied
  its compose file without `web/`, and passed in a run of its own with it).
- `up` on 250 real compose projects (the ones run on 1.7.1, `~/opmprobe/v180/out/final.tsv`): the 97 that came up whole on
  1.7.1 did on 1.8.0, and one more. 15 gave another result than on 1.7.1 in the first pass and were run again, twice each;
  the totals use those runs. 5 had run out of time, 1 had hit Docker Hub's pull limit, 2 had run while Docker was
  stopped, 4 gave 1.7.1's result when run again, 2 fail on both but now also for a setting their newer image asks for,
  and 1 now works (whether through the runtime or a newer image is not known). One of the 5, `aspnet-mssql`, ran out of
  time again and is counted by two later runs, the first without a limit. The images are today's, not the ones of 1.7.1's
  run. The binary was built from the working tree just before the advice about a subnet was committed.
- Not re-measured on 1.8.0: the numbers in `docs/benchmarks.md`, `host.docker.internal` registered as a DNS domain, and
  the rest of the sections below, which keep the version they name.

---

**Verified before that: 2026-11-08 / `container CLI version 1.7.1` (Homebrew formula `1.7.1`), macOS 27.2 only.**
The commands the parsers read were re-captured on 1.7.1 with the same script as for 1.6.1 (raw output in
`~/opossum-dogfood/results/v171-recapture/`, with `real-conformance.log`), and compared with the 1.6.1 files.
The sections below were not rewritten; what changed is listed here.

**What changed from 1.6.1 to 1.7.1, in the captures:**
- Of the 71 files 1.6.1 also has, none changed exit code. In the JSON of `ls -a`, `inspect`, `network ls`,
  `network inspect`, `image inspect` and `system status` no key is gone and none is new (`inspect-alias` has no
  JSON to compare: the one-label alias is refused on both).
- `container stop` and `delete` of a name that is not there now say
  `Error: notFound: "container with ID <name> not found"`, without the `internalError: "failed to … container"
  (cause: …)` around it. opossum does not read that line (a stop or delete of nothing is passed over on the
  exit code and `inspect`); the fakes say the new one.
- The `opossum config`, `up`, `images`, `ps` and `down -v` captures print the same as on 1.6.1, and `doctor`
  differs only in the version, counts and sizes.
- Other differences opossum does not read: the order of the keys in the `volume delete` refusal, which the
  builder image and images the captures list are, and the second line of a `delete` of several names.
- Still no exit code for a stopped container in `inspect` or `ls -a`.
- `make real-conformance` passes (3 tests; `real-conformance.log`).

**Measured on 1.7.1, against the last version each was measured on, outside the 1.6.1 captures:**
- `kill` of an absent name says the same `Error: notFound: …` line. There is no 1.6.1 capture of it; the fakes had
  the older wording, and say the new one.
- `start` of an absent name says `Error: container with ID <name> not found` (on 1.4.1, the last time it was
  taken: `get failed: container <name> not found`). The fakes say the new one.
- `container stats --format json` lists `cpuUtilization`, which the 2026-07-06 list of its keys below does not. There is
  no 1.6.1 capture of the JSON. opossum does not read the key.

**Measured on 1.7.1 outside the captures** (`error-wordings/diagnostics-171.txt`, one run each):
- The wordings OPSM-412, OPSM-502, OPSM-217, OPSM-103 and OPSM-107 read are as on 1.6.1, and each code came out of
  opossum on 1.7.1, for the shapes that file lists. OPSM-201's wording was not reached (OPSM-213 refuses the shape
  first). Other wordings the diagnostics read, build's among them, were not taken on 1.7.1.
- `kill` of a stopped container still says `no runtime client exists: container is stopped`. A second run of a name
  still says `container with id <name> already exists`.
- `container stop` of a process that ignores TERM took 5.19 s (8.2 s on 1.6.1, 5.35 s on 1.5.0), and left it `stopped`.
- `container logs -f` of a running container that had written nothing was still following after 4 s, as on 1.6.1.
- A build run on 1.7.1 used `container-builder-shim` 0.13.3 (the captures, taken before any build, list the 0.13.2
  builder left from before the upgrade).
- `hello`, `demo` (`examples/compose.yaml`), `app-stack` and `mcp-stack` ran `config → up → ps → logs → down -v`
  with every step exiting 0 (`~/opossum-dogfood/sprint-1108/`; `demo` first failed to build because the run had
  copied its compose file without `web/`, and was run again with it, `demo-summary.txt`).
- Not re-measured on 1.7.1: the numbers in `docs/benchmarks.md`, and the rest of the sections below, which keep the
  version they name.

---

**Verified before that: 2026-10-28 / `container CLI version 1.6.1` (Homebrew formula `1.6.1`), macOS 27.0.1 only.**
The commands the parsers read were re-captured on 1.6.1 with the same script as for 1.5.0, plus a few new
captures (raw output in `~/opossum-dogfood/results/v161-recapture/`, 71 files, with `real-conformance.log`)
and compared with the 1.5.0 files. The sections below were not rewritten; what changed is listed here.

**What changed from 1.5.0 to 1.6.1, in the captures:**
- Of the 63 files 1.5.0 also has, none changed exit code but the two cleanup steps, which named a container the
  new alias capture had failed to create. No key opossum reads that the captures contain is gone (see "Not
  measured" for the keys they do not contain).
- `opossum config`, `up`, `images` and `down -v` print the same as on 1.5.0; `ps` differs in the address and
  `doctor` in the version, counts and sizes.
- `container inspect` adds `variant` (`v8`) to a container's `configuration.platform`. opossum does not read a
  container's platform; `image inspect`'s `variants[].platform`, which it reads, did not change.
- `container --help` lists `build` and `builder` at the end (they are plugins now), `k8s` is now `cluster`, and
  `commit` is new.
- `--network <name>,alias=NAME` is new. An alias needs at least two labels unless a default DNS domain is set:
  `Error: alias "x" must be a fully qualified name with at least 2 labels, such as "api.example.test". …`
- Still no exit code for a stopped container in `inspect` or `ls -a`.
- `make real-conformance` passes (3 tests; `real-conformance.log`).

**Measured on 1.6.1 outside the captures** (one run each; the output is in the comments on #18, not in files):
- An image with no arm64 build runs without `--platform` (the platform now comes from the image). On 1.5.0,
  `container run --rm <amd64-only image> true` failed with `Error: platform linux/arm64`. A pull limited to
  `linux/arm64` of such an image still fails, with `does not support required platforms`.
- `container logs -f` of a running container that had written nothing was still following after 4 s (1.4.1
  returned at once).
- `container stop` of a process that ignores TERM took 8.2 s (5.35 s on 1.5.0).
- Four of the example projects, `hello`, `demo` (`examples/compose.yaml`), `app-stack` and `mcp-stack`, ran
  `config → up → ps → logs → down -v` with every step exiting 0 (`~/opossum-dogfood/sprint-1028/`; `demo` first
  failed to build because the run had copied its compose file without `web/`, and was run again with it,
  `demo-summary.txt`). `agent-sandbox`, `hello-db`, `local-ai-stack` and `web` were not run.

**Measured on 1.6.1 on 2026-10-30:**
- An image that lists several platforms and no arm64 is refused until a platform is given, with a wording
  of its own; `--rosetta` alone does not do it (local images only; the output is in
  `error-wordings/platform-several-no-arm64-161.txt`, row 2c of the wording table).
- A service with no `platform:` that runs an image another service builds with `platform: linux/amd64`, and
  starts after it (`depends_on` on the building service), starts and runs the amd64 build (`uname -m` said
  `x86_64` in both services; on 1.5.0 the second one failed with `OPSM-412`). With no `platform:` on either,
  both run arm64, as before. One run each; the output was not kept. Without `depends_on` the order is by
  name, and a service that comes first can be run before the image is built: not measured.
- A first pull from a registry of an image that lists several platforms and no arm64 (`ibmjava:8-jre`:
  amd64, ppc64le, s390x) is refused with the same wording as a local image. A pull of it limited to
  `linux/arm64` says `Error: unsupported platform Platform(… variant: Optional("v8") … _rawArch: "arm64")`,
  which opossum reads as no arm64 build; one limited to `linux/amd64` succeeds
  (`error-wordings/platform-several-fresh-pull-161.txt`).
- A service with `platform: linux/arm64` on a local image built for amd64 alone is refused with
  `Error: image … does not support linux/arm64; available: […]` (`--arch arm64` alone: `*/arm64`), where
  1.4.1 said `Error: platform linux/arm64`; with `platform: linux/amd64` it runs `x86_64`
  (`error-wordings/platform-not-supported-arm64-161.txt`, row 2d of the wording table).
- Network aliases (`--network <name>,alias=<name>`): a one-label alias is refused; one under the DNS domain
  (`<alias>.<project>.<domain>`) is reached by its short name through the search domain; names are not kept
  apart by network; a name or alias any container holds, running or stopped, is refused for another
  (`hostname(s) already exist`, `alias(es) already exist`, rows 14 and 15 of the wording table); an alias with
  a dot and the domain after it is reached by its short name from glibc and not from musl. The raw output, with
  opossum built from the change that passes aliases, `system status --format json` and docker compose v5.6.1's
  `run --use-aliases`, is in `error-wordings/network-aliases-161.txt`.

**Not measured on 1.6.1:**
- Keys opossum reads that no capture contains: a container's `publishedPorts` and `mounts[].type.volume.name`,
  an image's labels, every key of `stats --format json` (only the table was captured), a network's
  `configuration.ipv4Subnet`.
- Commands opossum runs that were not captured: `exec`, `logs -n`, `kill`, `cp`, `image tag`, `build`,
  `image pull --platform` (but for the two pulls above), `stats --format json`, and `run` with `-p`, `-e`, `--entrypoint`, `--user` or a bind
  mount; nor the 1.5.0 inventory (parallel starts, bind mounts of a file, a directory and a missing path,
  stopping twice).
- `system status` with the apiserver down (1.6.1 changed how it asks launchd).
- What `container start --attach` does on a stopped container.
- macOS 26.
- The sections the 1.5.0 list below names as not measured.

**1.5.0 の検証: 2026-10-01 / `container CLI version 1.5.0`（Homebrew formula `1.5.0`）。**
1.5.0 では、パーサが読むコマンドを実機で採り直した（生出力は `~/opossum-dogfood/results/v150-recapture/`、72 ファイル、
1.4.1 と同じ範囲）。**採り直したのは 1.4.1 の節の一部で、それ以外の節は 1.4.1（または初出の版）の採取のまま**
（下の「1.4.1 → 1.5.0 で変わったもの」に、1.5.0 で変わったものと未測定の節を挙げる）。
1.4.1 の採取は 2026-09-09（生出力は `~/opossum-dogfood/results/v141-recapture/`、78 ファイル、`capture.sh` で採り
`compare.sh` で 1.3.1 の同名ファイルと比べる。1.3.1 の分は `v131-recapture/`、68 ファイル。
各ファイルは `$ <コマンド>` → `--- exit code:` → `--- stdout ---` → `--- stderr ---` の形）。各節に
付いている古い採取日は、その記述が**最初に**確かめられた日。**1.4.1 で引き直していない節**は下の索引に
名指ししてある。「DNS 解決の挙動」の前半と `stats` の `--format` は 2026-09-05 に 1.3.1 で引いた
（末尾の「公開文書の実機主張」の節）。

**1.4.1 → 1.5.0 で変わったもの（索引・挙動の変化なし、文言のみ）**：
- 70 ファイルで exit code の変化は 0 件。JSON の key の消失も無い。`make real-conformance` の 3 本は PASS
- `container images ls`（複数形）の文言が `Plugin 'container-images' not found.` から
  `Error: unknown command 'images'` に変わった（exit 64 は同じ）。`container --help` から `PLUGINS:` 節が消えた
  （公式 1.5.0 の #2311・#2309）。opossum はどちらにも依存しない（`doctor` は単数の `image ls` を使う）
- 棚卸し（1.4.1 の値と同じ）：並行起動は直列のまま（1 本 0.71 秒・4 本同時 2.9 秒）、`stop` は同期（5.35 秒、1.4.1 は
  5.22 秒）・rc 0、exit code は取れない、不在の名前の `stop`・`delete`・`volume delete`・`network delete` は rc 1
- **1.5.0 でも未測定**：下の「1.4.1 で引き直していない節」（rosetta・arm64 の無い image・`port-attempt`・build 失敗の
  3 群ほか）、`dns create` のあとの外向き通信の修正（公式 #2256）、entrypoint が空の image に `command:` を渡す形の前後差
  （公式 #2296）

**1.3.1 → 1.4.1 で変わったもの（索引）**：
- `system status`：表のまま行が増え、名前が変わった——`appRoot`/`installRoot`/`logRoot` は `paths.*` に、
  `apiserver.*` は `server.*` に（`server.version` は版だけ）、`client.*`・`host.*`・`containers.total`・
  `containers.running`・`images.total` が増えた。**`status running` の行はそのまま**（opossum が読むのはこれだけ）。
  止まっているときは exit 1 で `apiserver is not running and not registered with launchd`（下の節）
- JSON 出力（`inspect`・`ls --format json`・`network inspect`）で `/` が `\/` とエスケープされなくなった
  （Go の decoder は両方読む）。パーサが読む key は 1 つも消えていない（label・mount・published port・
  network の付いたコンテナで 1.3.1 の `inspect` と like-for-like に比べた）。`network ls --format json` の
  builtin `default` に `configuration.labels.com.apple.container.resource.role: builtin` が増えた
- `container --help` に `clean`（`Clean one or more running containers`、`container clean [<container-ids> ...]`）が増えた。opossum は使わない
- 文言は同じ：`container not found: <name>`・`network not found: <name>`・`image not found: <ref>`・
  `stats` の `no such container: <name>`（exit 1、呼び出し全体が失敗）・volume in use の 2 行・
  `images ls`（複数形）の `Plugin 'container-images' not found.`（exit 64。**1.5.0 では `unknown command 'images'` に変わった**・exit 64 は同じ）・`run` の exit code 伝播（0/3）
- **1.4.1 で引き直していない節**：`run --platform`（rosetta・arm64 の無い image）、`port-attempt`（53・loopback）、
  `OPSM-103/107/201` の再現、`row6–9`（build の cache/resource/disk-full・volume in use via opossum）、
  DNS spike（複数 project の分離）、`builder status`（running 側）、`parser-ps-mixed`、`net-after-restart`。
  これらの節の主張は 1.3.1（または初出の版）の採取のまま

**1.2.2 → 1.3.1 で変わったもの（節ごとの注記が正、ここは索引）**：
**1.2.2 → 1.3.1 で変わったもの（節ごとの注記が正、ここは索引）**：
- `network inspect` / `network ls --format json`：`status.ipv6Subnet` が増えた（キー増のみ）
- `inspect` / `ls -a --format json`：`publishedPorts[].count`・`status.networks[].mtu`・
  `mounts[].type.volume.{cache,format,sync}` が増えた（キー増のみ。一度も起動していない
  `buildkit` は `status.startedDate` を持たず、stopped の run コンテナは持っていた——**観測2件、規則は未確認**）。
  opossum のパーサが読むキーは1つも消えていない
- `volume delete`：引数なしは `USAGE:` ブロックでなく `Error: no volumes specified and --all not
  supplied`（exit 1）。成功時は volume 名を stdout にエコーする（1.2.2 は無出力）
- `stats`：**不在のコンテナ名を渡すと `Error: no such container: <name>`・exit 1 で呼び出し全体が
  失敗する**（1.2.2 は黙って飛ばしていた）。stopped は今も飛ばして exit 0。→ opossum は
  存在するコンテナだけを渡す（`createdContainers`）
- `run --platform` の失敗2文言は両方健在だが、引き金が入れ替わった（下の節）
- `container images ls`（複数形）は 1.3.1 で `Plugin 'container-images' not found.`・exit 64（1.5.0 は `unknown command 'images'`・exit 64）。単数の
  `image ls` を使う（`doctor` の案内文を直した）。**1.2.2 で通っていたかは測っていない**（比較対象が消えていた）
- 更新直後、コンテナ側のネットワークが全滅した（egress・コンテナ間・DNS。CLI 自身の pull は
  ホスト側なので通る）。`opossum doctor` が `network containers can't reach the internet` で
  検出し、案内どおり `container system stop && container system start` で直った

**その回で「全節・変化なし」と書いたのは誤りだった（2026-08-23 訂正）。**
`--platform` の節が載せている失敗の文言は、1.2.2 で**もう1つ増えていた**。採り直したのは
**実機で再現できた部分だけ**で、`--platform` の節のうち**失敗時の文言**は、再現に arm64
ビルドの無い image が要るという理由で**引き金を実際に引き直していなかった**（同じ節の
`--platform --rosetta` で起動するほうは採り直してある）——にもかかわらず、まとめは全節に
ついて書いていた。
再現できなかった節がどれかを、そのときここに書いていれば済んだ話（→ #421 / #477 / #478）。

以前は 1.0.0 採取のまま2節だけが 1.1.0 で更新されており、版が混在していた。混在した
ゴールデンは「差分が出たとき、どの版で変わったのか」を答えられない——fake が現実と
一致していることの根拠がここ1枚にかかっている以上、更新のたびに**全節**を採り直す。

## `container system status`  (初出 2026-09-09、1.4.1)

opossum は `--format json`（1.4.1 で追加）を先に読み（`runtime.go` `SystemStatus`・`doctor.go` `checkRuntime`：
`status` が `"running"`、`client.version`／`server.version`、`resources.*`）、JSON が取れない版（1.3.1 には
`--format` が無い）では表の `status` 行だけを読む（`FIELD` が `status` で `VALUE` が `running`）。1.3.1 の表は
`status`・`appRoot`・`installRoot`・`logRoot`・`apiserver.*` の 9 行だった。1.4.1 の JSON（上がっているとき、exit 0）：

```
$ container system status --format json
{"client":{"appName":"container","build":"release","commit":"unspecified","version":"1.4.1"},"host":{"architecture":"arm64","cpus":8,"operatingSystem":"Version 26.6.2 (Build 25G83)"},"paths":{"appRoot":"/Users/<user>/Library/Application Support/com.apple.container/","installRoot":"/opt/homebrew/Cellar/container/1.4.1/"},"resources":{"containersRunning":0,"containersTotal":1,"images":18},"server":{"appName":"container-apiserver","build":"release","commit":"unspecified","version":"1.4.1"},"status":"running"}
```

1.4.1 の表：

```
$ container system status
FIELD               VALUE
status              running
client.version      1.4.1
client.build        release
client.commit       unspecified
host.os             Version 26.6.2 (Build 25G83)
host.architecture   arm64
host.cpus           8
server.version      1.4.1
server.build        release
server.commit       unspecified
server.appName      container-apiserver
paths.appRoot       /Users/<user>/Library/Application Support/com.apple.container/
paths.installRoot   /opt/homebrew/Cellar/container/1.4.1/
paths.logRoot       
containers.total    1
containers.running  0
images.total        17
```

止まっているとき（`brew upgrade` 直後、`container system start` 前）は **exit 1**：

```
$ container system status
apiserver is not running and not registered with launchd
$ container system status --format json
{"status":"unregistered"}
```

このとき `ls`・`image ls`・`network ls` も exit 1（`XPC connection error: Connection invalid` ＋
`Ensure container system service has been started with `container system start`.`）。
`system start` は `Launching container-apiserver... / Testing access... / Verifying machine API server is running...`
の 3 行。

## `container system dns list`  (exit 0)
```
DOMAIN
opossum
```
→ `DNSDomainExists(domain)`: 行を trim して一致判定。

## `container run --name <runtime が作れない名前>`  （exit 1 / 2026-09-14 に 1.4.1 で採取、#1002・#1011）
```
Error: container ID <name> is not a valid container ID
```
→ 名前が、2 文字以上 63 文字以下で、先頭が英数字、あとは英数字・`_`・`.`・`-` だけ、という形に合わないと断る（`_c1011`・`.c1011`・`c1011+x`・空白・`/`・`:`・`c1011é`、空の名前、1 文字の `a`・`7`、64 文字。`--name -` もこの文言で exit 1）。大文字（`C1011Up`）、2 文字の `ab`・`12`、途中の `_`、末尾の `-`・`.` は作る。`container create --name` も同じ文言と exit。stderr に出る（`run` は進捗行の後）。値の無い `--name`、`-` の後に文字が続く値（`-c1011`・`--`）は `Error: Missing value for '--name <name>'` で exit 64。image より後ろの `--name` はコマンドの引数として渡る（`run --rm alpine echo --name _x` は動く）。`--name` が 2 回あれば後の値。値を取らない flag は `-d`・`-i`・`-t`・`--init`・`--no-dns`・`--read-only`・`--rm`/`--remove`・`--rosetta`・`--ssh`・`--virtualization`（`container run --help`、`--name` の前に置いて実測）。`-h`・`--help`・`--version` も値を取らない（help や版を出して exit 0）。`--debug` は一覧に載っているが、`run` の後ろでは `Unknown option '--debug'`（exit 64）。値を取る flag の値が `-` で始まると、その flag の値の欠落として exit 64（`run -l -x` → `Missing value for '-l <label>'`、`--user -1` も同じ）。空の `--name=` は次の引数を値として取る、`-it` のようなまとめた短い flag も読まれる、`""` は image として読まれ `invalid format for image reference`（2 巡目のレビューアが実測）。fake が読むのは opossum が渡す形（分けた flag と `--name <名前>`）で、`=` の形・まとめた短い flag・`--`・`-h`/`--help`/`--version`・`--debug`・`-` で始まる他の flag の値（opossum は compose の `user: "-1"` から `--user -1` を渡す、#996）・末尾の値の無い flag は写さない。opossum は `--name <名前>` を image の前に 1 回だけ渡し、service と one-off の container 名の長さを作る前に断り（`checkContainerNameLength`）、seed の名前は 63 文字に詰める（`SeedContainerName`）。3 つの fake の `run` はこの文言と exit を返す（`internal/shimcontract`）。

## `container run -v <runtime が作れない volume 名>:<target>`  （exit 1 / 2026-09-14 に 1.4.1 で採取、#1017）
```
Error: invalid volume name '<name>': must match ^[A-Za-z0-9][A-Za-z0-9_.-]*$
```
→ `-v` の `:` より前が volume 名として読まれ、先頭が英数字でない（`_nk17`・`.nk17`）、英数字・`_`・`.`・`-` 以外を含む（`nk17+a`・空白・`nk17@a`・`nk17é`）、256 文字、のどれでもこの文言で断る。`:ro` を付けても同じ。1 文字の `q`、先頭の数字 `9nk17`、大文字 `NK17Up`、末尾の `.`・`_`・`-`、255 文字は作る。`-v` が複数あると最初に合わない名前を言い、その前の正しい volume も作らない（container も残らない）。`/` を含む source は path として読まれる（絶対 path と `./bind` は bind mount、`nk17/a` は `Error: path 'nk17/a' does not exist`）。空の source（`:/x`）は匿名 volume を作る。不正な `--name` は `-v` の前後どちらにあっても先に断られ（`container ID … is not a valid container ID`）、使用中の名前も先に断られる（`container with id … already exists`）。image の取得も先（無い image は `HTTP request … 401 Unauthorized`）。opossum が渡す source は、絶対 path か volume 名だけ（`-v <source>:<target>` の後ろに compose の mode（`:ro` など）がそのまま付く。相対の bind も絶対 path にしてから渡し、`volume create` は呼ばない）。3 つの fake の `run` は、image より前の `-v` でこの文言と exit を返す（`internal/shimcontract`）。`--volume`・`--mount`・`:` の無い `-v` の値は写さない。

## `container run --name <既存の名前>`  （exit 1 / 2026-09-13 に 1.4.1 で採取、#912）
```
Error: container with id <name> already exists
```
→ 既存が running でも stopped でも**同じ文言**（状態は `inspect` で読む）。別の理由の失敗（image 無し＝`HTTP request … 401 Unauthorized`、名前不正＝`container ID … is not a valid container ID`）とは語が重ならない。

**同じ拒否の 2 つ目の綴り**（exit 1 / 2026-09-13、`up --force-recreate` の delete と run の間に別ループが同名を `run -d` し続ける race で採取、6 回中 3 回）：
```
Error: container already exists: <name>
```
→ 相手の作成が進行中のときはこちらの文になる。判定は両方の綴りを取る（`RunRefusedNameTaken`）。1 つ目の綴りしか知らない判定は、この窓では毎回すり抜ける。

## `container network create <name>`  （新規, exit 0）
```
<name>
```

## `container network create <name>`  （runtime が作れない名前, exit 1 / 2026-09-14 に 1.4.1 で採取）
```
Error: invalid network name: <name>
```
→ 名前が、英小文字・数字・`.`・`_`・`-` だけでできていて先頭と末尾が英小文字か数字、という形に合わない（大文字 `n1004-X`・`Xn1004`、`n1004-a+b`、先頭の `.`・`_`、末尾の `-`・`.`・`_`）か、63 文字を超える（64 文字で断り、63 文字は作る）。`n1004..x`・`0n1004_z9`・`9` は作る。出力は stderr だけ、成功時は名前だけを stdout。flag は名前の前にも後ろにも書ける（`create rv1004-p --label x=y` は作る）。名前が無い、または `-` で始まる名前は flag として読まれ、`Error: Missing expected argument '<name>'` と usage で exit 64。opossum は宣言の key をこの規則に写像し（`compose.NetworkRuntimeKey`）、長さは作る前に断り、名前を最後に渡す。3 つの fake は最後の引数を名前として読み、この文言と exit を返す（`internal/shimcontract`）。

## `container network create <name>`  （既存, exit 1）
```
Error: network <name> already exists
```
→ `EnsureNetwork`: 出力に `already exists` を含めば「既存＝OK」として nil（2026-09-12 まで素の `exist` で判定していて、下の overlap も「既存」と読んでいた）。

## `container network create --subnet <cidr> <name>`  （subnet が既存 network と重なる, exit 1 / 2026-09-12 に 1.4.1 で採取）
```
Error: IPv4 subnet 10.91.0.0/24 overlaps an existing network with subnet 10.91.0.0/24
```
→ network は作られない。`EnsureNetworkLabeled` はこれを失敗として返す（`up` は `couldn't create network` で止まる）。docker compose の同じ場面は `Pool overlaps with other one on this address space`。`--subnet 10.96.0.0`（CIDR でない）は usage error（`See 'container network create --help'`）、`--subnet` を 2 つ渡すと後の 1 つだけが効く。`--subnet-v6` だけを渡すと IPv4 は runtime が選ぶ。`network inspect` は `--subnet` で作った network の subnet を `configuration.ipv4Subnet`／`ipv6Subnet` に、選ばれた方を `status.*` に置き、status の IPv6 は gateway の address 形（`fd00:1::1/64`）で書く。

## `container network delete <name>`  （存在, exit 0）
```
<name>
```

## `container network delete <name>`  （不在, exit 1）
```
Error: failed to delete one or more networks: ["<name>"]
```
→ `DeleteNetwork`: この文字列は **`not found` を含まない**。`networkAlreadyGone` が
`failed to delete one or more networks` も「既に無い」と見なして誤警告を抑制する。

## `container network delete <name>`  （container が attach、running でも stopped でも同じ, exit 1 / 2026-09-12 に 1.4.1 で採取）
```
failed to delete network: ["id": <name>, "error": invalidState: "cannot delete subnet <name> with referring containers: <container>"]
Error: delete failed for one or more networks: ["<name>"]
```
→ 不在との違いは **`failed to delete one or more` と `delete failed for one or more` の語順だけ**（`networkAlreadyGone` は前者だけを「無い」と読む）。runtime が文言を揃えたら不在＝使用中になる側なので、`TestFidelityNetworkAlreadyGone` にこの実文言を置いてある（#902）。

## `container network inspect <name>`  （存在, exit 0）
```
[
  {
    "configuration" : {
      "creationDate" : "2026-07-22T07:47:15Z",
      "labels" : { },
      "mode" : "nat",
      "name" : "<name>",
      ...
```
1.3.1: `status` に `ipv6Subnet` が増えた（`ipv4Gateway`/`ipv4Subnet` はそのまま）。抜粋部は一致。
`network create --label opossum.project=demo <name>` で作った network は `configuration.labels` に `"opossum.project" : "demo"` を持つ（2026-09-27 に 1.4.1 で採取。label なしで作ると `"labels" : {\n\n      }`＝空の object）。`network delete <a> <b>` は 2 つ渡すと両方消える。`NetworkLabels` はこの `configuration.labels` を読み、compose file の `name:` を持つ network を `down` が消してよいかの判定（label が project と一致）に使う。
`container network create --internal <name>` で作った network は `configuration.mode` が `"hostOnly"`（`--internal` 無しは `"nat"`。2026-09-27 に 1.4.1 で採取）。`NetworkHostOnly` はこれを読み、既存 network が `internal:` の宣言と食い違うか判定する。

## `container network inspect <name>`  （不在, exit 1）
```
Error: network not found: <name>
```
→ `NetworkExists`: 終了コードだけを見る。`destroy` はこれを削除の可否のゲートに
使うので（存在しない網を計画に並べない）、この契約が崩れると destroy は `down`
より消し残す。2026-07-30 に macOS 26 上で実測。

## `container stop <name>` / `container delete --force <name>`  （2026-09-13 に 1.4.1 で採取、inu の実測 `~/opossum-dogfood/del934/probe{1..5}.sh`）

`stop` の exit code は「止まったか」を答えない：

| 対象の状態 | `stop` rc | 出力 |
|---|---|---|
| 動いている | 0 | `<name>` |
| 停止済み | 0 | `<name>` |
| exit 済み | 0 | `<name>` |
| 存在しない | **1** | `Error: internalError: "failed to stop container" (cause: "notFound: "container with ID <name> not found"")` |

`stop` は同期（inu の実測、2026-09-13 13:0x 頃に Slack で報告、issue には未転記）：SIGTERM を無視する process（`trap "" TERM; sleep 300`）でも rc 0 が返った時点で `inspect` は `stopped`（所要 5.22 s、途中の state は `running` のままで `stopping` は現れない）。

`delete --force` は 8 形（running／stopped／exited／SIGTERM 無視／exec 張り付き／volume 書き込み中／起動中と競合／2 本同時）で全部 rc 0・消えている。存在しないときだけ rc 1：

```
Error: internalError: "failed to delete container" (cause: "notFound: "container with ID <name> not found"")
```

→ `Runtime.Stop`／`Delete` は rc を捨てる（届く error は notFound だけ）。「止まった／消えた」は `inspect` の `status.state`／不在で確かめる（#926）。fake の `stop`／`delete`／`inspect` はこの表を写している。

## `container inspect <name>`  （不在, exit 1）
```
Error: container not found: <name>
```
→ `InspectIP`: capture がエラーを返すため `""`（stopped 扱い）。

## `container inspect <name>`  （稼働中, exit 0）
`status.state` に状態（`running` / `stopped`）、`status.networks[].ipv4Address` に IF アドレス、
`configuration.publishedPorts[]` に公開ポート（`containerPort` / `hostAddress`（`0.0.0.0`）/
`hostPort` / `proto`）。詳細な JSON は `fake-container.sh` の inspect ケースを参照。
1.3.1 で増えたキー：`publishedPorts[].count`・`status.networks[].mtu`・`mounts[].type.volume.{cache,format,sync}`
（`encoding/json` は黙って捨てる。シムの形は 1.3.1 の真部分集合のまま）。
→ `Inspect(name)`: この1回のパースで State / IP / Ports / Labels / Exists を取り出し、
`ps` の IP・PORTS・STATUS 列と、IP/Label 系ヘルパの両方に使う。
ラベルは `configuration.labels`（マップ）。`run -l opossum.project=<name>` を付けると:
```
"configuration" : { "labels" : { "opossum.project" : "demo" }, ... }
```
→ `InspectLabel(name, key)`: これを読んでコンテナの所属プロジェクトを判定。`--dns-domain` 未設定
（bare 名）時の同名衝突ガードと所属メタデータに使う。

## DNS 解決の挙動（spike で確認 / 複数プロジェクト分離の根拠）
**両方とも 1.3.1 で引き直した**（後半は 2026-09-04、前半は 2026-09-05 `p1c-unregistered-domain.txt`：
`--dns-search clmproj`（未登録）で bare `y` も `y.clmproj` も `NXDOMAIN`、exit 1）。
- **登録済みドメイン必須**: `--dns-search proj1`（未登録）だと相手を bare 名で引くと **NXDOMAIN**。
  登録済み `opossum` なら解決成功。`system dns create` は sudo・システム共有。
- **サブドメインで名前空間化できる**: `--name db.<proj>.opossum` ＋ `--dns-search <proj>.opossum`
  にすると、登録済みドメインが `opossum` 1つでも `db.<proj>.opossum` が登録・解決され、peer は
  bare `db` を**自プロジェクトの** `db.<proj>.opossum` に解決する（実機で proj1/proj2 が別 IP に
  解決することを確認）。→ opossum はこれで単一ドメインのまま複数プロジェクトを自動分離する。

## `container inspect <name>`  （終了済み, exit 0）— **終了コードは出ない**（2026-09-09 に 1.4.1 で再確認：`v141-recapture/inspect-stopped-exit3.txt`、`exit 3` のコンテナに終了コードの field は無い）
プロセスが終了したコンテナは `status.state: "stopped"` になり、`status.networks` は空配列。
採取（`run --name X alpine:3.20 sh -c 'exit N'` 後に inspect）で確認した重要事実:
**exit 0 のコンテナと exit 3 のコンテナの inspect 出力は `state:"stopped"` で完全に一致し、
終了コードを表すフィールドは存在しない**。
```
"status" : { "networks" : [ ], "startedDate" : "...", "state" : "stopped" }
```
→ `depends_on: service_completed_successfully` の成否判定に inspect は使えない。
終了コードが観測できるのは **フォアグラウンド `container run` の戻り値のみ**（`run ... sh -c 'exit 3'`
の rc=3 を確認）。このため opossum は completed 対象サービスを `-d` なしで実行して exit 0 を待つ。
（この盲点は「JSON 形を推測せず実機出力を採取する」方針で先に潰した。）

## `container volume delete <name>`  （#59 `down -v` の根拠 / 2026-07-03 実機確認）
```
# 1.3.1（引数なし, exit 1）:
Error: no volumes specified and --all not supplied
# 1.2.2 までは USAGE: container volume delete [--all] [--debug] [<names> ...] のブロックだった
```
（`delete` は `rm` エイリアスあり。使用中の volume は `volume 'X' is currently in use and cannot be
accessed by another container, or deleted` ＋ `Error: delete failed for one or more volumes: [...]`・exit 1。
1.4.1（2026-09-12 採取）：不在は `Error: failed to delete one or more volumes: ["<name>"]`、使用中は
`failed to delete volume: ["id": <name>, "error": invalidArgument: "volume '<name>' is currently in use and cannot be accessed by another container, or deleted"]` ＋ `Error: delete failed for one or more volumes: ["<name>"]`——
running でも stopped でも同じ。`resourceInUse` は `in use` で使用中だけを警告、不在は静か（`TestFidelityResourceInUse`、#902））
実機ラウンドトリップ（初出時は `container CLI version 1.0.0`）:
```
$ container volume create opossum-review-vol   # 作成
$ container volume ls                           # -> named / local として一覧
$ container volume delete opossum-review-vol    # 削除（exit 0。1.3.1 は volume 名を stdout にエコー。「無出力」は 1.0.0 期の記録で、1.2.2 は未測）
$ container volume ls                            # -> もう出ない（削除確認）
```
→ `runtime.DeleteVolume(name)` は `volume delete <name>` を発行（best-effort、使用中/不在は無言でスキップ）。
`Down(removeVolumes=true)`（`down -v`）が `namedVolumes()`（bind/匿名を `isHostPath` で除外）に対して発行する。

## `container stats [<names>...] [--no-stream]`  （#108 `opossum stats` の根拠 / 2026-07-06 実機採取）
`Container ID` / `Cpu %` / `Memory Usage`（`x MiB / y GiB`）/ `Net Rx/Tx` / `Block I/O` / `Pids` を表示。
既定はストリーミング（ライブ更新）、`--no-stream` で1スナップショットのみ、`--format json|table|yaml|toml`。
```
$ container stats --no-stream <name>
Container ID  Cpu %    Memory Usage         Net Rx/Tx            Block I/O            Pids
<name>        0.79%    29.41 MiB / 1.00 GiB 18.08 KiB / 0.57 KiB 25.68 MiB / 0.00 KiB 6
```
実機で確認した重要挙動: **複数コンテナ名を渡すと1テーブルにまとめて表示**し、**stopped のコンテナは
グレースフルにスキップ**（running 分のみ表示、exit 0）。**不在の名前は 1.3.1 では飛ばさない**——
`Error: no such container: <name>`・exit 1 で、同時に渡した running 分も表示されない（1.2.2 は
飛ばしていた。2026-09-04 実測、`stats-absent-only.txt` / `stats-multi-with-stopped.txt`）。
→ `opossum stats` は出力をパースせず passthrough（`runtime.Stats` が `stream` で stdio 直結）するため
出力形式には依存しないが、**渡す名前は存在するコンテナに絞る**（`Orchestrator.createdContainers`）。
`--format json|yaml` は 2026-09-05 に `--no-stream` と組んで引いた（`p14-stats-format.txt`：json は
`[{"blockReadBytes":…,"cpuUsageUsec":…,"id":…,"memoryLimitBytes":…,"memoryUsageBytes":…,"networkRxBytes":…,"networkTxBytes":…,"numProcesses":…}]`
の 1 要素配列、yaml は同じキーのリスト）。`table`/`toml` とストリーミング既定は help の記述のまま。

## `container image inspect` / `image delete`  （#126 `opossum images` / `down --rmi` の根拠 / 2026-07-06 実機採取）
`opossum images` の PRESENT 判定と `down --rmi` の削除に使う。実機で採取した exit セマンティクス:
```
$ container image inspect alpine:3.20        # 存在  -> exit 0
$ container image inspect nonexistent:none   # 不在  -> exit 1
$ container image delete --force nonexistent:none   # --force で不在を無視 -> exit 0
```
→ `ImageExists(ref)` は `image inspect <ref>` の exit code（0=present）。`DeleteImage(ref)` は
`image delete --force <ref>`（best-effort、不在/使用中は無言でスキップ、コンテナ削除後に実行）。
サブコマンド名は `image {inspect,delete}`（`delete` は `rm` エイリアスあり、`list` は `ls`）。

## `container image` の下の subcommand（初出 2026-10-02、container 1.5.0・#1472）
fake の `image` が何を寛容に通しているかを決めるための採取。存在しない image（`neko1472-nothere:1`）と
存在しない file だけを使い、何も作らず・消していない。opossum が打つのは `delete`・`inspect`・`load`・`pull`・`save`・`tag`。

| 打ったもの | rc | 出力（stdout と stderr） |
|---|---|---|
| `image inspect <不在>` | 1 | `Error: image not found: <ref>` |
| `image inspect`（引数なし） | 64 | `Error: Missing expected argument '<images> ...'`＋`Usage: container image inspect …` |
| `image delete <不在>` | 1 | `Error: failed to delete one or more images: ["<ref>"]` |
| `image delete --force <不在>` | 0 | 空 |
| `image delete`（引数なし） | 1 | `Error: no images specified and --all not supplied` |
| `image tag <不在> <target>` | 1 | `Error: image with reference <source>` |
| `image tag`（引数なし） | 64 | `Error: Missing expected argument '<source>'` |
| `image save -o <file> <不在>` | 1 | `failed to get image for reference <ref>: notFound: "image with reference <ref>"`＋`Error: failed to save image(s)`（file は作られない） |
| `image save`（引数なし） | 64 | `Error: Missing expected argument '<references> ...'` |
| `image load -i <不在の file>` | 1 | `file does not exist: ["path": <path>]` |
| `image load`（stdin が空） | 1 | `Error: failed to extract archive: no entries found in archive` |
| `image pull <名前解決できない host の ref>` | 1 | 進捗 `[1/2] Fetching image …` を出し続けたあと失敗 |
| `image pull`（引数なし） | 64 | `Error: Missing expected argument '<reference>'` |
| `image push <不在>` | 1 | `Error: image with reference <ref>` |
| `image bogus`（知らない subcommand） | 64 | `Error: Unexpected argument 'bogus'`＋`Usage: container image [--debug] <subcommand>` |

見分けどころ：**不在の image に対する `inspect`・`delete`・`tag`・`save`・`push` は全部 rc 1**で、文言は 4 通り
（`image not found`・`failed to delete one or more images`・`image with reference`・`notFound`）。引数が足りないときは
rc 64（`delete` だけ rc 1）。`--force` だけが不在の delete を rc 0 にする（opossum の `DeleteImage` が使う形）。
fake 3 本は `inspect` の在る・無い（`IMAGE_ABSENT`・消した印）以外、`image` の下を全部 rc 0 で通す（shell は
`fake-container: unknown command image` を出して rc 0）。

## `container run --platform <p> [--rosetta]`  （#130 compose `platform:` の根拠 / 2026-07-06 実機採取）
`container run --help` に **`--platform <platform>`**（マルチプラットフォーム image 用）、**`--rosetta`**（コンテナ内 x86-64 エミュ有効化）、`-a/--arch`（既定 arm64）が存在。amd64 専用 image は arm64 既定だと失敗するが、`--platform linux/amd64 --rosetta` で起動可能:
```
$ container run -d --platform linux/amd64 --rosetta redislabs/redismod   # amd64 専用 image
$ container exec <name> redis-cli ping   # -> PONG（Rosetta で稼働）
```
→ `runtime.Run` は `RunOptions.Platform` があれば `--platform <p>` を発行し、`p` に `amd64`/`x86_64` を含めば
`--rosetta` も付与。`orchestrator` は compose `platform:`（`Service.Platform`）を配線。

### 失敗時の文言（**1つではない** / 2026-08-23 に 1.2.2 で採取）

この節は長く `does not support required platforms` だけを載せていた。**1.2.2 はもう1つの言い方もする**ので、両方を書く。どちらが出るかは image によって決まり、選べない:

```
# 1.2.2: image index が arm64 を持たない（excalidraw/excalidraw-room:latest）——取得前に落ちる
$ container run --rm excalidraw/excalidraw-room:latest true
Error: platform linux/arm64
# 1.3.1: 同じ image は 12 blob を全部取得してから、下の「does not support」で落ちる（2026-09-04）。
# `Error: platform linux/arm64` のほうは、amd64 だけの image を既定 arm64 で走らせると出る
# （platform-image-no-arm64-131.txt）。2文言とも 1.3.1 に健在、引き金が入れ替わっただけ

# 取得してから不一致が分かる（Compose-Examples/examples/cs2-dedicated-server, atlas）
Error: image sha256:6822b9… does not support required platforms
```

**名指しされるのは「無いほうの platform」**。arm64 だけの image を amd64 として要求すると、そう言う:

```
$ container build --platform linux/arm64 -t x:test .   # arm64 だけの image を作る
$ container run --rm --platform linux/amd64 x:test true
Error: platform linux/amd64
```

だから `platform linux/` に広く一致させてはいけない——**この失敗に「その platform を要求しろ」と答えることになる**。`runErrorHint` は arm64 の形だけを、`Error: ` から始めて一致させる。`platform linux/arm64` だけだと `--platform linux/arm64` という**正当な指定**の部分文字列でもあるので、この失敗**以外**から来たテキストを拾わないため（`RunError.Stderr` に入るのは子プロセスの stderr だけで、コマンド行が混ざる経路は現状無い——「いま誰かが指させる経路」への備えではない）。

前の節が「1.2.2 で全節を採り直して変化なし」と書いているのに、この文言の変化は入っていなかった。**引き金を実際に引き直していなかった**ため（→ #421 への追記、#478）。

## 診断が一致させている文言と、その引き方  （2026-08-23 に 1.2.2 で確認、2026-09-04 に 1.3.1 で引き直し）

opossum は、ランタイムの出力の文言に一致させて案内を出す。**一致しなくなっても、出るのは
「案内が無い」状態**で、テストは古い文言を入力にしているので緑のまま——**壊れた形ではなく、
最初から無かった形**に見える（実際に起きた: #477）。

だから、それぞれ**どう引くか**をここに書く。**引けなかったものは、「引けない」ではなく
「どの経路を試して、どうなったか」を書く**——この表を書く過程で「引けない」と3回書いて、
**3回とも別の経路が見つかった**（うち**上流の文言まで届いたのは2件**で、残る1件は経路だけ）。
示せるのは**思いついた道で届かなかったこと**までで、それは
「引けない」とは違う。

**数え方**：単位は「**別々に引かないと確かめられないもの1つ**」＝表の1行。`OPSM-412` の2つの
文言は**別の image が要る**ので2行（片方だけ黙りうることは #477 が実証した）。`buildhint` の
3群は、1群につき1つの状況で引けると見込んで3行にしていた——**経路については確かめた**
（3群とも独立に発火する）。上流の文言のほうは未確認なので、そちらを引いたときに割り直す
かもしれない。数える対象で答えが変わるので、3つとも書いておく：**一致させている文字列は17個**、
**複数条件の AND を1つに畳むと14**（`OPSM-107` が1、`OPSM-103` が2、畳まれる）、
**`grep -o 'strings.Contains'` で数えるソース上の出現は10**（`buildhint` は8文言を1つの
ループで回す。`grep -c` は行を数えるので9——1行に2つある箇所があるため）。
行11・12 は正規表現と `strings.Fields` なのでこの数には入らない（行10 は `runtime.go` の
`strings.Contains` で、行9 と同じもの）。

**この表が数えているのは、ランタイム自身の出力の文言に一致させていて、外れると
「何も言わなくなる」もの**。2つの軸で切っている:

- **上流が image のもの**は別（#480）——`OPSM-101`（`initdb:` + `lost+found`）と
  `OPSM-105`（`chown` + `Operation not permitted`）と `OPSM-110`（`(unused mount/volume)` +
  `pg_upgrade`）は、コンテナのログに一致させている。この面の生出力もここに置いてある
  （`pg17-*.txt` 7件・`pg18-*.txt` 8件）が、**この表には入れない**——上流が image である以上、
  版でなく image の tag と採取日で読む。下の「image 由来の文言」の表と `ImageWordings` がそれ（#480）
- **外れても見えるもの**は別——`runtime.go` の `"exist"`（network create の冪等化）は文言が
  ずれると**失敗する**。`"not found"`（teardown の冪等化）は失敗しないが、**余計な警告が出る**。
  どちらも見える。**黙るのは見えない**

**この2軸で外れる上流が他にもある**（射程外だが、同じ壊れ方をする）：`audit.go` の tinyproxy
ログ（`Request (file descriptor N):`——外れると egress の宛先一覧が黙って空になる／上流は
image）、`compose/load.go` の go-yaml の文言（**上流はライブラリ**という第3の上流。外れ方は
一様ではない——`yaml:` は素のエラーに退化するだけだが、`already defined at line` が外れると
**キーの二重定義に「値の形が違う」という別の助言**が出て、`cannot unmarshal` が外れると
**エコーされた値が消されずに出る**＝#450/#451 で直した情報漏れが戻る）、`hoststats.go` の `pgrep`/`lsof` の出力（外れると
HOST FOOTPRINT が黙って `—`／上流はホストのコマンド）。

行6〜12 は `[OPSM-nnn]` を持たないが（build の3群も `hint: …` だけでコードが無い）、
**外れると何も言わなくなる**ので入れている。
コードを索引にするのではなく、**黙り方**で切ること。**行11・12 は黙るより悪い**——
「問題なし」と言う。

**「未確認」は「引き方が無い」ではない**——引いていない、というだけ。**書けるのは
「どこまで確かめたか」だけ**で、「確かめようがない」は別に示さないと言えない
（上の3件がその実例）。

**列が2つある理由**：**経路**（この文言に当たれば案内が出る、という配線が生きているか）と
**上流の文言**（`container` などが**いまもその文言を出すか**）は別のこと。前者は文言を自分で
偽装すれば確かめられるが、それでは**上流が言い換えたことは永久に検出できない**。この表が
存在する理由は後者なので、混ぜない。

| # | 診断 | 一致させている場所 | 上流の文言（**全部**が捕獲物に入っていること） | **経路** | **上流の文言** |
|---|---|---|---|---|---|
| 1 | OPSM-412 | `orchestrator.go` `runErrorHint` | `does not support required platforms` | `raw:platform-does-not-support-131.txt` | `raw:platform-does-not-support-131.txt` |
| 2 | OPSM-412 | 同上 | `Error: platform linux/arm64` | `raw:platform-image-no-arm64-131.txt` | `raw:platform-image-no-arm64-131.txt` |
| 3 | OPSM-107 | 同上 | `failed to resolve` `in rootfs` | `raw:rootfs-resolve-131.txt` | `raw:rootfs-resolve-131.txt` |
| 4 | OPSM-201 | 同上 | `Address already in use` | `raw:port-in-use-duplicate-publish-131.txt` | `raw:port-in-use-duplicate-publish-131.txt` |
| 2b | OPSM-412 | `orchestrator.go` `unsupportedPlatformArm64` | `Error: unsupported platform Platform(` `_rawArch: "arm64"` | `unverified` | `raw:platform-unsupported-fresh-pull-141.txt` |
| 2c | OPSM-412 | `orchestrator.go` `severalPlatformsWithAmd64` | `Error: image ` ` has multiple platforms (` `variant: nil, _rawOS: "linux", _rawArch: "amd64")` | `raw:platform-several-no-arm64-161.txt` | `raw:platform-several-no-arm64-161.txt` |
| 2d | OPSM-412 | `orchestrator.go` `arm64NotSupportedWithAmd64` | `Error: image ` ` does not support ` `; available: [` `variant: nil, _rawOS: "linux", _rawArch: "amd64")` | `raw:platform-not-supported-arm64-161.txt` | `raw:platform-not-supported-arm64-161.txt` |
| 5 | OPSM-103 | `isStorageAttachmentError` | `VZErrorDomain` `Code=2` `storage device attachment is invalid` | `raw:vzerror-shared-named-volume-131.txt` | `raw:vzerror-shared-named-volume-131.txt` |
| 5b | image を取れない | `orchestrator.go` `imageFetchFailed` | `Error: HTTP request to ` ` failed with response: ` `/manifests/` `/blobs/` | `unverified` | `raw:image-fetch-refused-141.txt` |
| 6 | build（cache 破損） | `buildhint.go` | `unable to read root manifest` | `raw:build-cache-path-only-131.txt` | `unverified` |
| 7 | build（resource） | 同上 | `rpc error: code = Unavailable` | `raw:build-resource-path-only-131.txt` | `unverified` |
| 8 | build（disk full） | 同上 | `No space left on device` | `raw:build-disk-full-131.txt` | `unverified` |
| 7b | build（resource・実際の文言） | `buildhint.go` `isResourceExhaustedLine` | `Error: resourceExhausted: ` | `raw:build-resource-exhausted-150.txt` | `raw:build-resource-exhausted-150.txt` |
| 8b | build（registry が image を断る） | `buildhint.go` `isImageRefusedLine` | `Error: ` `: "HTTP request to ` ` failed with response: ` `/manifests/` | `raw:build-image-refused-141.txt` | `raw:build-image-refused-141.txt`（`/manifests/` のみ。`/blobs/` は unverified） |
| 9 | volume の削除警告 | `runtime.go` `resourceInUse` | `in use` | `raw:volume-in-use-via-opossum-131.txt` | `raw:volume-in-use-131.txt` |
| 10 | image の削除警告 | `runtime.go` `DeleteImage` 経由の `resourceInUse` | `in use` | `path-tried:image-in-use-not-reached-131.txt` | `unverified` |
| 11 | `doctor` の storage 警告 | `doctor.go` `parseReclaimable` | `GB (` | `raw:doctor-inputs-131.txt` | `raw:doctor-inputs-131.txt`（`GB` と `MB` のみ。`B`/`KB`/`TB`/`PB` は unverified） |
| 12 | `doctor` の builder 警告 | `doctor.go` `parseBuilder` | `running` `MB` | `raw:doctor-inputs-131.txt` | `raw:doctor-inputs-131.txt`（`running`・`stopped`・`MB` のみ。`GB` は unverified） |
| 13 | OPSM-416 | `orchestrator.go` `execFormatError` | `failed to exec [` `Exec format error` | `unverified` | `raw:exec-format-error-150.txt` |
| 14 | OPSM-502（alias なしでやり直す） | `netalias.go` `aliasesHeld` | `Error: alias(es) already exist: [` | `raw:network-aliases-161.txt` | `raw:network-aliases-161.txt` |
| 15 | OPSM-217 | `netalias.go` `hostnameHeldAsAlias` | `Error: hostname(s) already exist: [` | `raw:network-aliases-161.txt` | `raw:network-aliases-161.txt` |

**文言列とコードは、コード側の宣言で結ばれている。** 上流の文言に当てる各パッケージは
`UpstreamWordings`（`internal/runtime/upstream.go` の型）に「どの関数が・どの文言に」を宣言し、
検査が宣言と表を両方向で突き合わせ、宣言の各文言が**その関数の本体**（とそのファイル直下の
`var`/`const`——regexp はそこに住む）で**比較の文脈**のリテラルとして実在することを見る。比較の文脈と
数えるのは `strings`/`regexp` の比較関数の引数・`==`/`!=` の両辺・`case`・**`[]string` の要素**
（署名の一覧をループで当てる形。ユーザ向けの文の一覧もこの形なら通る——ここが一番緩い扉）。
行を痩せさせても、宣言を足して行を足さなくても、その関数の一致を消して（別の関数に同じ語が
残っていても）宣言を残しても赤になる。**宣言せずに書いた一致と、上の形以外で書いた一致は、
これまでどおり誰にも見えない**——宣言は書く側の義務。

**文言列に書くのは、上流が出す文字列だけ。** コードの識別子やファイル名は「一致させている
場所」に出す。混ぜていたときは、`runtime.go` のような**コード側の名前まで「上流の文言」として
数えられていた**。

**「全部が入っていること」を検査する。** 1つでも入っていれば通す形だと、`MB` のような短い語が
**別の捕獲物のダウンロード進捗行に偶然入っていて**通ってしまう。行5 のような AND の判定は、
上流が3つのうち2つを言い換えても**1つ残っていれば緑**になる——診断が壊れる変化を、表の検査が
見逃す。

**行6〜8 の文言は、群の代表1本だけを書いている。** 各群は3本・2本・3本あり、引いたのは
1本ずつ。**残りは `unverified`**——「ほか2つ」と書いて全部引いたように読ませない。



**セルは3つのうち1つで始める。** そのあとに括弧で**到達範囲**を足してよいが、
**形が決まっている**——`（X のみ。Y は unverified）`。eval が見るのは**この形だけ**で、
**中身の広さは誰も見ていない**——同じ形のまま「実は全部確認済み」と書けば通る。形を決めたのは、
散文の留保が**セルの断定と反対のことを言える**のを止めるためであって、
「狭いことしか書けない」ようにはなっていない。

- **`raw:<ファイル>`** — `testdata/error-wordings/` に保存した生出力を指す。**そのファイルに、
  その文言が実際に入っている**
- **`path-tried:<ファイル>`** — 経路を試した記録。**届かなかった**ことの記録も含む
- **`unverified`** — 引いていない

**なぜ散文の留保ではなく、セルの3値にするか。** この表を書く過程で、私は自分の出力を「上流の
文言」として2回書いた（行8 と行11）。どちらも散文には正しい説明を書いていたのに、セルは
「確認済み」に見えたままだった。**指す生出力が無ければ `raw:` は書けない**——その形にすれば、
同じ間違いは書こうとした時点で止まる。

**`internal/runtime/wordingcite_test.go` が機械で確かめる**——セルが3値のどれかで始まること、
捕獲物が `testdata/error-wordings/` の `.txt` として実在すること、**`raw:` の捕獲物に、その行の
文言が全部入っていること**、注が**決めた形**であること、行が12あること、セルの数が
崩れた行を落とさないこと。

**捕獲物のうち、`#` と `$ ` で始まる行は証拠に数えない。** レシピやコマンドは自分で書いて
いるので、そこに一致させると**表が自分の書いたものを引用して確かめたことにする**。実際、
行12 は `builder status` を文言として挙げていたが、それは**私が書いた `$ container
builder status` の行にしか無かった**——この検査を入れて初めて分かった。

**ただしこれは「手で書いた行」と同じではない。** 落ちるのは行頭のこの2種類だけで、buildkit の
進捗行（`#1 [resolver] …`）のような**本物の出力も一緒に落ちている**（厳しい側に外れている）。
逆に、opossum 自身が印字した行（`warning: [OPSM-…]`、`hint:`）は**本文として残る**ので、
**上流の文言の証拠として通ってしまう**。`#`/`$ ` の除外が塞いだのは自己引用そのものではなく、
その一部でしかない。

(3) が要る理由：(2) だけだと**指す先を別のファイルに差し替えても通る**。実際、この eval の
最初の版はそうなっていて、しかもテストのコメントには「その文言が入っている」と書いてあった
——**テストの説明が、テストの到達範囲より広い**。この表が扱っている誤りそのものを、
その表を守るテストがやっていた。

**引き方（レシピ）は下に移した。** 表は「何を、どこまで確かめたか」だけを言う。



**行10 が「未確認」な理由**：思いついた経路では届かなかった。1.2.2 の記録は opossum の出力だけ
だったが、**1.3.1 では `container image delete` の stderr と終了コードまで採った**
（`image-in-use-not-reached-131.txt`：`--force` なしで exit 0、stderr は `Reclaimed 1.17 GB in disk
space` だけ、`in use` は無い）。**ただし「その image を running コンテナが使っていた」ことは捕獲物に
無い**——同じ採取で走っていたのは alpine の `v131recap-run` だけで、消した image のコンテナは
`--platform` の失敗で立っていない。だから「`--force` のせい」か「image 側に使用中ガードが無い」かは
**この記録からは言えない**。原因は未確認・別の経路があるかも分からない、は 1.2.2 のまま。

**行11・12 の「〜のみ」が意味すること**：一致させているのは**分岐のある形**で、上流から
引いたのはその一部だけ。行11 は `GB` と `MB`（`B`/`KB`/`TB`/`PB` は未観測——1.2.2 では `0 B (0%)`
が出ていたが 1.3.1 の捕獲物には無い）、行12 は `running`・`stopped`・`MB`（`GB` は未観測）。**分岐を列挙したまま「確認済み」と書くと、
確かめていない分岐まで確かめたことになる。**

**行6〜8 の「経路のみ」が意味すること**：`RUN` の出力に文言を書けば hint は出る——**配線は
生きている**。だが発火させたのは**こちらが書いた文字列**であって、`container` が出したもの
ではない。**上流が言い換えても、このレシピは永久に緑のまま通る。** 行8 で実際に当たったのは
alpine の busybox `dd` が出した `No space left on device` で、Apple の builder の文言ではない。

**最初はこれを行1〜5 と同じ列に「1.2.2 で確認」と書いていた。** 経路を確かめただけなのに、
上流を確かめたように見える書き方をしていた——`#477` の「誰かが確かめたはず」を、今度は
確かめた側が作っていた。列を分けたのはそのため。

生出力は `testdata/error-wordings/`。corpus 走査の2件も同じ場所に取り込んである
（リポジトリの外を指していると、eval が確かめられない）。

**6〜8 を「0件だから噛み合っていない」と読まないこと。** corpus 走査の母数（`df402-imageonly.txt`）は
`build:` を持たないプロジェクトだけで、実測で **75件中0件**。build の経路は**構造的に通らない**ので、
走査で0件でも何も分からない。区別するには **build を持つ corpus** が要る。

### レシピ：`failed to resolve … in rootfs`（OPSM-107）

```yaml
services:
  m:
    image: alpine
    volumes:
      - ./notthere.conf:/etc/passwd   # 存在しない bind source を、コンテナ内のファイルへ
    command: sleep 20
```

opossum は存在しない bind source を**ディレクトリとして作る**ので、コンテナ内のファイルパスに
載らない。

### レシピ：`Address already in use`（OPSM-201）

**同じプロジェクトの2サービスが、同じ host port を publish する。**

```yaml
services:
  a: { image: alpine, ports: ["19532:19532"], command: sleep 25 }
  b: { image: alpine, ports: ["19532:19532"], command: sleep 25 }
```

この分岐は **pre-flight が見落としたときの受け皿**。pre-flight は「**いまホストでそのアドレスが
塞がっているか**」しか訊かず、しかも**何も起動する前**に訊く。「同一プロジェクトの2サービスが
同じアドレスを要求していないか」は訊かないので、その時点ではどちらも「空いている」。両方が
通り、1本目が bind し、2本目がランタイムで失敗してここへ来る。

（同じ関数の `seen` はサービスをまたいで共有されているが、**それは原因ではない**——同じ
アドレスを2度叩かないための dedupe で、サービスごとに probe しても結果は変わらない。
その時点では誰もポートを握っていないので。）

**届かなかった道も書いておく**（次に同じ道を辿る人のために）:

- ランタイム自身の DNS が握る **53 を publish** → pre-flight が捕まえる。`netstat` でワイルドカードに
  リスナがあるので、probe が確実に落ちる
- **別プロジェクトの動いているコンテナ**と同じポート → 同じく pre-flight が捕まえる
- **loopback だけを握る TCP リスナ**（`127.0.0.1:port`）→ **pre-flight の死角は実在する**
  （Go の `net.Listen` は `SO_REUSEADDR` を立てるので、ワイルドカード probe が成功してしまう）。
  **しかしランタイム側も失敗せず、コンテナは起動する**ので、ここへは来ない。
  `port-attempt-loopback.txt` に、リスナが実在した `lsof` と probe が見えなかった出力を残してある

### レシピ：`in use` の警告（行9）

**A の named volume を、B が `external: true` で握ったまま A を `down -v`。**

```yaml
# xa/compose.yaml
services: { a: { image: alpine, volumes: ["data:/d"], command: sleep 60 } }
volumes: { data: }

# xb/compose.yaml — A の namespaced volume を実名で握る
services: { b: { image: alpine, volumes: ["av:/d"], command: sleep 60 } }
volumes: { av: { external: true, name: xa_data } }
```

`xa` で `opossum down -v`:

```
Stopping a
Removing volume xa_data
warning: could not remove volume "xa_data": it's still in use by a container — stop the container, then remove it with `container volume delete xa_data`
```

**最初は「引けない」と書いていた。** 自分のコンテナは `down` が先に止めるし、named volume は
project 名前空間なので他プロジェクトからは触れない——と考えたため。**`external: true` で実名を
書けば触れる**。「設計上塞がっている」ではなく「**思いついた経路では届かなかった**」だった。

**image 側は、この経路では届かなかった**（`image-in-use-not-reached.txt`）。別プロジェクトの
コンテナが同じ image で走っている状態（記録に `container ls` の証跡あり）で `down --rmi all`
→ `Removing image alpine`、警告なし。`DeleteImage` は `--force` を付けているが、**コードの
コメントはそれを「不在の image を無視する」意味で説明していて**、「使用中でも消える」は
この1回の実測からの推測。**別の経路があるかは分からない。**

### レシピ：build が disk full（行8）

**ホストのディスクを埋める必要はない。** `buildErrorDetector` は build のストリーム全体を
見ているので、`RUN` の出力に文言が出れば足りる:

```dockerfile
FROM alpine
RUN dd if=/dev/zero of=/dev/full bs=1M count=1
```

```
opossum: building service "b": exit status 1
hint: the build ran out of disk space — Apple's builder pulls multi-GB base images …
```

**最初は「引き方が無い（ディスクを故意に埋める必要がある）」と書いていた。** どこで文言が
出ても発火することを見ていなかった。

### レシピ：`VZErrorDomain` …（OPSM-103）

**同じ named volume を2サービスが同時に持つ。**

```yaml
services:
  a: { image: alpine, volumes: ["shared:/data"], command: sleep 25 }
  b: { image: alpine, volumes: ["shared:/data"], command: sleep 25 }
volumes: { shared: }
```

named volume の attach は排他なので、2本目が
`Error Domain=VZErrorDomain Code=2 "The storage device attachment is invalid."` で落ちる。

## image 由来の文言（#480・上流は `container` でなく image の entrypoint）

`container` の文言表と同じ三つ組で結ぶ——宣言（`internal/orchestrator/imagewordings.go`）・コードの literal・
捕獲物（`testdata/error-wordings/`、ヘッダに image の tag と採取日）。image が更新されると `container` を
上げていなくても黙りうるので、「最後にその文言を見た日」は捕獲物のヘッダの日付で読む。

| 一致させている場所 | 文言 | image | 捕獲物 | 最後に見た日 |
|---|---|---|---|---|
| `pgVersionedLayoutHint` | `(unused mount/volume)` | postgres | `pg18-named-old-datadir.txt` | 2026-08-23 |
| `pgVersionedLayoutHint` | `pg_upgrade` | postgres | `pg18-named-old-datadir.txt` | 2026-08-23 |
| `initdbNotEmptyHint` | `initdb:` | postgres | `pg17-external-volume-lostfound-131.txt` | 2026-09-06 |
| `initdbNotEmptyHint` | `lost+found` | postgres | `pg17-external-volume-lostfound-131.txt` | 2026-09-06 |
| `chownCrashHint` | `chown` | postgres | `pg17-bind-old-datadir-131.txt` | 2026-09-06 |
| `chownCrashHint` | `Operation not permitted` | postgres | `pg17-bind-old-datadir-131.txt` | 2026-09-06 |
| `chownCrashHint` | `Operation not permitted` | redis | `redis-chown-131.txt` | 2026-09-06 |
| `chownCrashHint` | `Operation not permitted` | mongo | `mongo-chown-131.txt` | 2026-09-06 |
| `chownCrashHint` | `Operation not permitted` | clickhouse | `clickhouse-chown-131.txt` | 2026-09-06 |
| `chownfailure.go` | `chown: .: Operation not permitted` | redis | `redis-chown-131.txt` | 2026-09-06 |
| `chownfailure.go` | `chown: changing ownership of '/data/db': Operation not permitted` | mongo | `mongo-chown-131.txt` | 2026-09-06 |
| `chownfailure.go` | `chown: changing ownership of '/var/lib/clickhouse/': Operation not permitted` | clickhouse | `clickhouse-chown-131.txt` | 2026-09-06 |

**2026-09-06 の採り直しで分かったこと**：clickhouse の綴りが `chown: /var/lib/clickhouse/: …` から
`chown: changing ownership of '/var/lib/clickhouse/': …` に変わっていた（image の更新。`chownPathRE` は両方を
読むので動作は不変——これが #480 の言う「container を上げなくても上流が変わる」の実例）。postgres 17 は
chown の前に `chmod: …: Operation not permitted` も出す（chown 行は健在）。採取手順は
`~/opossum-dogfood/results/v131-images/capture.sh`、image の digest は各捕獲物のヘッダ。8/23 の捕獲物
（`pg17-*`・`pg18-*`・`redis-family-chown-split.txt`）は #485/#486 の記録としてそのまま残す。

## `container ls -a --format json` (初出 2026-07-15、2026-08-26 に採り直し)

Array of objects; opossum's `List` reads `configuration.id` (the container
name), `status.state`, `configuration.labels`, the named volumes under
`configuration.mounts`, and `configuration.networks` — the rest is ignored.

**`configuration.networks` and `status.networks` are not the same list.** The
one under `status` is the attachments a *running* container has: a stopped
container's is empty. The one under `configuration` is what it was set up with
and stays. Anything asking "what is sitting on this network" has to read the
configuration side, or every stopped project looks like it is on nothing.

Both below are from one `container ls -a --format json` on 2026-08-26, split
into one object each and cut down (nothing was written by hand). Kept:
`configuration.id`, `configuration.labels`, `configuration.networks`,
`image.reference`, and the whole of `status` — the last because the difference
between a running entry and a stopped one is what its `networks` holds. Cut:
`initProcess`, `resources`, `platform`, `creationDate`, `capAdd`, `dns` and
their like, and also `configuration.mounts`, which `List` does read but which
has a section of its own further down. A running one:

```json
[{"configuration":{"id":"buildkit","labels":{"com.apple.container.plugin":"builder","com.apple.container.resource.role":"builder"},"image":{"reference":"ghcr.io/apple/container-builder-shim/builder:0.13.1"},"networks":[{"network":"default","options":{"hostname":"buildkit"}}]},"status":{"networks":[{"hostname":"buildkit","ipv4Address":"192.168.69.23/24","ipv4Gateway":"192.168.69.1","ipv6Address":"fde4:16e7:4f31:e6b8:f0b9:c8ff:fe41:f702/64","macAddress":"f2:b9:c8:41:f7:02","network":"default","variant":"reserved"}],"startedDate":"2026-08-22T15:32:05Z","state":"running"}}]
```

And a stopped one from the same listing — an empty `status.networks` beside a
`configuration.networks` that still names the network:

```json
[{"configuration":{"id":"cache.proj.opossum","labels":{"opossum.config-hash":"995d24914399a4f7","opossum.project":"proj"},"image":{"reference":"docker.io/library/redis:7-alpine"},"networks":[{"network":"proj-net","options":{"hostname":"cache.proj.opossum.","mtu":1280}}]},"status":{"networks":[],"startedDate":"2026-08-23T06:55:25Z","state":"stopped"}}]
```

## `container network ls --format json` (初出 2026-08-26)

Array of objects; opossum's `Networks` reads `configuration.name` and
`configuration.labels`.

Two of the five this machine had on 2026-08-26, picked for the difference
between them; the other three look like the first. Every field of the two is
here — unlike the container listing above, these objects are small.

The runtime marks what it made for itself with
`com.apple.container.resource.role: builtin` — `default`, the network the image
builder sits on. Nothing created for a project carries a label at all, so an
empty `labels` is the ordinary case rather than a missing field.

```json
[{"configuration":{"creationDate":"2026-07-22T07:47:15Z","labels":{},"mode":"nat","name":"agent-sandbox-net","options":{},"plugin":"container-network-vmnet"},"id":"agent-sandbox-net","status":{"ipv4Gateway":"192.168.65.1","ipv4Subnet":"192.168.65.0/24"}},{"configuration":{"creationDate":"2026-08-21T00:06:11Z","labels":{"com.apple.container.resource.role":"builtin"},"mode":"nat","name":"default","options":{},"plugin":"container-network-vmnet"},"id":"default","status":{"ipv4Gateway":"192.168.69.1","ipv4Subnet":"192.168.69.0/24"}}]
```

The `plugin` field names the process the runtime runs for the network:
`container-network-vmnet`, one per network, resident for as long as the network
exists.

## `container volume ls` (初出 2026-07-15)

A table with a header row and NAME/TYPE/DRIVER/OPTIONS columns (not JSON).
`VolumeExists` matches the first column of each line.

```
NAME                                  TYPE       DRIVER  OPTIONS
vz_tmp                                named      local
nmcheck                               named      local
53f55c9f-57c1-40da-bebc-6ba37f66d917  anonymous  local
```

## `container build -l` と `image inspect` の label（初出 2026-09-17、container 1.4.1）

opossum は build に `-l opossum.project=<project>` を付ける（#1113）。読む側（`down --rmi local` が
「この project の build が作った image か」を訊く）はまだ無い（#1126）。そのための採取。

```
$ container build --progress plain -l opossum.project=p1114 -l opossum.service=web -t neko1114/labeled:v1 .
--- exit code: 0
$ container image inspect neko1114/labeled:v1      # 抜粋：label のある場所
[{"variants":[{"config":{"config":{"Labels":{"opossum.project":"p1114","opossum.service":"web"}, …}}}], …}]
```

あわせて測ったこと（同日、独立レビューアの実測を含む）：

- `-l` と Dockerfile の `LABEL` が同じ key のとき、**`-l` が勝つ**
- `-l` を足しても外しても build cache は効く（`#5 CACHED`）
- docker compose v5.5.1 は自分の build に `com.docker.compose.project`／`.service`／`.version` を付け、
  `docker image save` → `container image load`（`opossum import`）のあとも **そのまま残る**
- `-t` に tag の無い名前を渡すと `:latest` で入り、`image inspect`・`run` は tag の有無どちらの綴りでも見つける

## Dockerfile の `# syntax=` は読まれない（初出 2026-09-17、container 1.4.1 / docker 29.8.0）

`docs/compatibility.md` の `build` の行の主張の採取。3 回、別々の人が測って同じ結果
（#1112 の 1 巡目のレビューア・inu・#1114 の 4 巡目のレビューア）。

```
# Dockerfile の 1 行目が  # syntax=neko1114/nosuchfrontend:v99  （存在しない frontend）
$ container build --progress plain -t <tag> .
--- exit code: 0        （image ができる）
$ docker build -t <tag> .
--- exit code: 1
ERROR: failed to resolve source metadata for docker.io/neko1114/nosuchfrontend:v99
```

## internal network と名前解決（初出 2026-09-21、2026-09-23 に足した、container 1.4.1）

container の DNS は **container が最初に attach した network の gateway** が答える。
だから「internal な network では名前が引けない」は正しくなく、**引く側の 1 つ目が
internal かどうか**で決まる。3 度に分けて実機で採った（最後の 1 行は 2026-09-23 に、表の条件を確かめるために採り直したもの）。

| 形 | `getent ahosts <相手>` | `wget http://<相手>:8080/` |
|---|---|---|
| 引く側 `[aaa(internal), zzz]`、相手も `zzz` にいる | 無回答 | `bad address` |
| 引く側 `[zzz, aaa(internal)]`（非 internal が 1 つ目）、相手の 1 つ目も `zzz` | 返る | 届く |
| 同じ引く側で、相手の 1 つ目が共有していない network（`[front, aaa, zzz]`） | 返る | `download timed out` |
| 引く側・相手とも internal だけ（`[aaa]`） | 無回答（rc 2） | `bad address 'api:8080'` |
| **答える側** `[pint(internal), back]`、引く側は `back` のみ | **`192.168.128.2`（`pint` 側）が返る** | `download timed out` |
| 同じ形で答える側を `[back, pint]` に入れ替え | `192.168.69.2`（`back` 側） | 届く |

読み方：

- **引く側**の 1 つ目が internal → その container は**名前を 1 つも解決できない**（`[OPSM-203]` の担当）。
- 引く側が解決できても、**届くかどうかは相手の 1 つ目で決まる**（2・3 行目）——返ってくる address は相手の
  1 つ目のもので、それを共有していなければ届かない。これが `[OPSM-211]` の言っている形。
- **答える側**の 1 つ目が internal → **DNS には載る**。internal 側の address で答えるので、
  その network を共有していない相手には届かない（`[OPSM-211]` の担当。順序を入れ替えると届く）。
- 最後の 2 行は `container inspect` が出す address とも一致した。

## 公開文書の実機主張（#533 の unverified 分 / 2026-09-05 に 1.3.1 で採取）

README・`docs/compatibility.md`・`docs/troubleshooting.md`・`docs/networking.md`・`docs/agent-sandbox.md` が
述べる「実ランタイムの事実」のうち、fake では確かめられず `unverified` に残っていたものを実機で引いた。
生出力は `~/opossum-dogfood/results/v131-claims/`（`probe.sh` が採取手順そのもの、`p<番号>-*.txt` が
`$ <コマンド>` → 出力 → `[exit N]` の形）。image は `alpine:3`、network は既定の `default` と
`network create --internal` で作った一時 network。

| 主張（文書） | 実機（1.3.1） | ファイル |
|---|---|---|
| `<service>.<project>.<domain>` で相手を引ける（compat「Container names」・README） | `nslookup b.clm.opossum` が A/AAAA を返し ping 到達。`resolv.conf` は `nameserver <gateway>` だけなので **bare `b` は NXDOMAIN**——bare 名は `--dns-search <proj>.<domain>` を付けて初めて `d` → `d.clm.opossum` に解決する（opossum は `runtime.go` の `DNSSearch` でこれを付けている） | `p1-dns.txt` / `p1b-dns-search.txt` |
| 未登録ドメインでは bare 名が NXDOMAIN（上の「DNS 解決の挙動」前半） | `--dns-search clmproj`（未登録）で `y` も `y.clmproj` も NXDOMAIN・exit 1 | `p1c-unregistered-domain.txt` |
| `internal:` network に名前解決は無い／host には届く（networking・agent-sandbox・troubleshooting） | 名前解決は無い（`nslookup` はタイムアウト）。**ただし理由は文書と違った**：gateway（`192.168.128.1`）にも host の LAN IP にも ping は届く。gateway の 53 番へ直接引くと `read: Connection refused`——**経路が無いのではなく、internal network の gateway は DNS を出していない**。peer の IP への ping は届く。1.1.1.1 は 100% loss | `p2-internal.txt` / `p2b-internal-ip.txt` |
| `network_mode: none` は loopback だけ・名前解決も egress も無い（compat） | `ip addr` は `lo` のみ、`resolv.conf` 相当は無く nslookup は `127.0.0.1` に `Connection refused`、`ping 1.1.1.1` は `Network unreachable` | `p13-network-none.txt` |
| named volume は同時に 1 コンテナだけ（troubleshooting・README） | 2 つ目の `run -v clm_fresh:/data` が `Error: failed to bootstrap container … VZErrorDomain Code=2 "The storage device attachment is invalid."`・exit 1。1 つ目は running のまま | `p3-volume-exclusive.txt` |
| 作りたての volume は空ではなく `lost+found` を持つ（compat「DB data dirs」） | `volume create` 直後の `ls -la /data` に `lost+found` だけがある | `p11-fresh-volume.txt` |
| bind mount は host 所有で `chown` できない（compat・troubleshooting・README） | mount は `virtiofs`。**mount point 自体の `chown` は `Operation not permitted`（exit 1）**。中に作ったファイル／サブディレクトリの `chown` は **exit 0 だが所有者は `0:0` のまま変わらない**（黙って効かない）。文書の「`Operation not permitted` で落ちる」は data dir 自体を chown する DB image の経路 | `p12-bind-chown.txt` |
| `inspect` は終了コードを出さない（compat「service_completed_successfully」・troubleshooting「restart」） | 前景 `run … sh -c 'exit 3'` の戻り値は 3。その後の `inspect` の `status` は `networks: []`・`startedDate`・`state: "stopped"` の 3 キーだけ | `p4-inspect-exitcode.txt` |
| restart で IP が変わり、名前は保たれる（troubleshooting「restart」） | `stop` → `start` で `ipv4Address` が `.16/24` → `.17/24`（MAC も変わる）。`configuration.id` と `status.networks[].hostname` は同じ | `p8-restart-ip.txt` |
| socket の bind mount は動く／symlink 先が socket なら runtime が拒む（README・compat「Won't manage」） | 実 socket を `-v` すると中では `socket` 型として見える。symlink を `-v` すると `Error: mount failed with errno 95 … type=none` で **起動自体が失敗**（exit 1） | `p5-socket.txt` |
| サービスの VM に `/dev/kvm` は無い（troubleshooting「No Docker-in-Docker」） | `ls /dev/kvm` → `No such file or directory` | `p6-nested-kernel.txt` |
| WireGuard（`NET_ADMIN` + `/lib/modules`）は動かない（compat「Won't run at all」） | `/lib/modules` は無い（kernel `6.18.15`）。`--cap-add NET_ADMIN` を付けても `ip link add wg0 type wireguard` は `RTNETLINK answers: Not supported`（付けないと `Operation not permitted`）。`dummy` 型も `Not supported` | `p6-nested-kernel.txt` |
| builder の既定は 2 CPU / 2 GB（troubleshooting「Troubleshooting builds」） | `container system property ls` の `[build]` が `cpus = 2`・`memory = "2048mb"`。`[container]` の既定は `cpus = 4`・`memory = "1gb"` | `p7b-property.txt` |
| `system dns create` は再起動をまたいで残る（README「Setup」） | `/etc/resolver/containerization.opossum`（`domain opossum` / `nameserver 127.0.0.1` / `port 2053`）の日付は 6/20、`kern.boottime` は 9/5——再起動後も `system dns ls` に `opossum` が出る | `p9-dns-persist.txt` |
| `ports: - "3000"`（host 側なし）は runtime が受けない（compat「Published ports」） | `run -p 3000` → `Error: invalid publish value: 3000`・exit 1（コンテナは作られない） | `p10-port.txt` |
| `logs`/`exec`/`cp` に不在の名前 | いずれも exit 1。`logs`：`failed to get logs for container X (cause: "internalError: "failed to open container logs: notFound: "container with ID X not found""")`／`exec`：`Error: get failed: container X not found`／`cp`（両向き）：`failed to copy from|into container X (cause: "notFound: "container with ID X not found"")` | `p15-absent.txt` |
`start` に不在の名前も同じ形（1.4.1、2026-09-27 に採取）：`Error: get failed: container X not found`・exit 1（`exec` と同じ文言）。
| `logs -f` に signal（`internal/shimcontract` の契約の行） | container 1.4.1（2026-09-15）。`container logs -f <name>` を自分の process group に置き、2 秒後に signal を送って wait status を読んだ：SIGINT → `code=130 signal=0`、SIGTERM → `code=143 signal=0`（どちらも捕まえて自分の exit code で終わる）、SIGHUP → `code=0 signal=1`（signal で死ぬ）。`-f` 無しの `logs` は、小さいログではその前に読み終えて exit 0 | perl で fork・setpgrp・waitpid |
| `cpus: N` は `-c N`（compat「`mem_limit` / `cpus`」） | container 1.4.1（2026-09-24・この Mac は 8 CPU）。`container run -d -c N alpine` の `inspect` は `cpus: N`（書かないと 4）で、**中から見える `nproc` は N+1**（1→2、2→3、4→5、7→8、書かないと 5）で、**8 が天井**（8・9・9999 は `nproc` 8）。`-c 9999` は **rc 0 で断られず**、`inspect` に 9999 が残る。opossum を通さず直打ちしても同じ | `~/opmprobe/out/raw-20260924T114422Z-12810/`（compose 経由 8 点）・`v1255i.sh-20260924T115247Z.txt`（直打ち） |
| `-p` の host 側と container 側の本数が揃わないとき（`internal/shimcontract` の契約の行・#1280） | container 1.4.1（2026-09-26）。`container run -d -p 47020:80-82`（host 1 本・container 3 本）、`-p 47030-47031:80-83`（2 本と 4 本）、`-p 47040-47042:80`（3 本と 1 本）は、**3 つとも `Error: publish host and container port counts are not equal: <host>:<container>`・exit 1**（container は作られない）。文の末尾は書いた綴りから host address と protocol を落とした形（`127.0.0.1:7000-7001:80` → `7000-7001:80`、`47000-47001:80/udp` → `47000-47001:80`、`[::1]:…`・`0.0.0.0:…` も同じ・inu の実機 12 形の測定 2026-09-26）。数が揃う `-p 47014-47016:80-82` は通り、`inspect` は 1 件・`count: 3`・下端の hostPort | 自分の名前（`neko-p1280-x`）で 1 つずつ `run`→`delete` |
| network の label の断り（fake の `network create`・#1729・#1817） | container 1.5.0（2026-10-07、`container network create --label=<k>=<v> <name>`、専用の名前 `neko-lbl-…` で 1 つずつ `create`→`delete`、約 80 形）。**規則は `network create --label` にだけあり**、`volume create --label` と `create --label` は同じ key を何でも通す（rc 0）。key は「小文字・数字・`-` の語（両端は英数字。`a--b` は 1 語）を、1 つの `.` か `/` でつないだ列」：通る＝`a`・`z`・`0`・`a1`・`1a`・`a.b`・`a-b`・`a--b`・`a.b.c`・`a/b`・`a.b/c`・`a.b-c.d`・`0.0`・長さ 128、断る＝`A`・`aB`・`a_b`・`_a`・`a:b`・`é`・`.a`・`a-`・`/a`・`a b`・`a<TAB>b`・U+00A0・`a..b`・`a//b`・`a./b`・`a.-b`・`a-.b`・`a/-b`・`a/.b`。**断りは 3 種類**で、いずれも rc 1：`"invalid_label_key_content"), metadata: ["key": "<key>"])`（内容）／`"invalid_label_key_length"), metadata: ["key": "<key>", "maxLength": "128"])`（key が 129 文字以上）／`"invalid_label_length"), metadata: ["label": "<k=v>", "maxLength": "4096"])`（`key=value` の全体が 4097 文字以上。**単位は文字**：`é` を 2048 個並べた値は通る）。**複数に当たるときに言うのは、key の長さ → key の内容 → 全体の長さの順で最初のもの**。値が空（`k=`）・key が空（`=v`）は、`=` を含む label 全体を key として名指す（`"k="`・`"=v"`。長さの判定もその全体に対して：`=` と 5000 文字は `key_length`）。値に空白・改行・`é` は通る。値の長さは `k=` と 4094 文字（全体 4096）まで。`x=y=1`（key `x`）は通る。`--label=-x=1` は検査に届いて key を断る（apart の `--label -x=1` は rc 64）。network の**名前**は、`_` を含む `neko_lbl_x` を rc 0 で通す（shell の fake も通す） | 自分の名前（`neko-lbl-…`）で 1 つずつ `create`→`delete`。key の通る・断る 39 形を fake の契約の行と並べ直して、不一致 0 を確かめた |
| 値を取る option に、別の引数として `-` 始まりの値を渡した形（fake の `network create` と `build`・#1730） | container 1.5.0（2026-10-07、引数の解析で止まるので何も作られない）。**rc 64、`Error: Missing value for '<flag> <metavar>'`**：`network create --label -x=1`・`--label --label=b=2`（metavar は `--label <label>`）、`build --target -x`（`--target <stage>`）・`--build-arg -X=1`（`--build-arg <key=val>`）・`--label -x=1`（`--label <key=val>`）・`--tag -x`（`--tag <name>`）、`volume create`・`run`・`create` の `--label -x=1` も同じ。**解析の断りは label の中身の断り（rc 1）より先**に出る（`--label=A=1 --label -x=1` も `--label -x=1 --label=A=1` も rc 64）。結合形（`--label=-x=1`）は値を取り、`invalid_label_key_content`（rc 1）。**単独の `-` は値**：`network create --label -`・`build --target -`・`build --label -` は先へ進む（`build --tag -` は `invalid reference -`、rc 64）。opossum は結合形で渡す（#1423）ので届かない。fake の守り：`internal/shimcontract`（`network create`・`build` は #1730、`volume create`・`run` の `--label` は #1932。`create` は opossum が使わず、どの fake にも無い）。 |
| `exec` の値を取るフラグ（fake の `exec` の読み・#1691） | container 1.5.0（2026-10-06）。`container exec --help` の値を取るフラグ：`-e/--env`・`--env-file`・`--gid`・`--uid`・`-u/--user`・`-w/--workdir/--cwd`・`--ulimit`（`-i`・`-t`・`-d` は取らない）。**11 種の綴り（と `--env=A=1` の結合形・`-i -e A=1`）すべてで、ない名前は `Error: get failed: container <name> not found`・rc 1、ある名前は rc 0**（値は名前と読まれない） | 自分の名前（`neko-ex1691-…`）の `sleep` の container に 1 つずつ `exec`→`delete` |

**引いていないもの（1.3.1 では unverified のまま）**：macOS 15 での網分離（この Mac は 26）、build の cache 破損／
resource／disk full の上流文言（表の行 6–8）、ベンチ値・コーパス実測値・Homebrew 手順（実ランタイムの事実ではない）。

**Elasticsearch の cgroup クラッシュ（2026-09-06 に引いた）**：7.16.3・7.17.0（同梱 JDK 17.0.1）は 1.3.1 でも
`CgroupInfo.getMountPoint() … null` で起動直後に落ちる。7.17.28（JDK 22.0.2）は `started` まで行き 9200 が応答。
VM 側は `cgroup2` を `/sys/fs/cgroup` に controller 無しでマウント（`/proc/self/cgroup` は `0::/`）。落ちるかは
image の JDK で決まる（`p16-es-cgroup.txt`）。

**文書を直したもの**：internal network の名前解決が無い**理由**（`docs/networking.md` の表と箇条書き、
`docs/agent-sandbox.md`）。「resolver のある gateway へ経路が無い」から「gateway は届くが DNS を出して
いない」へ。
| `--ulimit` に負の数を渡した形（opossum：`-1` は nofile 以外は runtime に渡し、nofile の `-1` と他の負の数は compose の段階で断る・#1923・#1967） | container 1.5.0（2026-10-08、`container run --rm --name neko19xx-N --ulimit <v> alpine:latest sh -c 'ulimit -l; ulimit -Hl'`、自分の名前・`--rm`）。**`-1` は nofile 以外で無制限**：`memlock=-1`・`nproc=-1`・`stack=-1` は soft・hard とも `unlimited`、`core=-1` も動く（nofile 以外の runtime が受ける 14 種の名前すべてで `-1` と `-1:-1` が無制限：core・cpu・data・fsize・locks・memlock・msgqueue・nice・nproc・rss・rtprio・rttime・sigpending・stack〔独立レビューが 17 の名前×9 の値＝153 回で確認〕。`as` と存在しない名前は `unsupported ulimit type`。`data`・`stack` の `1024:-1` は soft の 1024 byte が小さすぎて rc 139〔`data=0`・`stack=0` も同じで、-1 とは関係ない〕）。`memlock=1024:-1` は `1`（KB）・`unlimited`。**`nofile=-1`・`nofile=-1:-1`・`nofile=1024:-1` は起動に失敗する**（rc 1、`vmexec error … NSPOSIXErrorDomain Code=1 "Operation not permitted"`）。**他の負の数は runtime が断る**：`memlock=-2`・`nproc=-2`・`nofile=-2` は rc 1、`invalid ulimit value '-2' for '<name>': must be a non-negative integer or 'unlimited'`。`memlock=-1:1024`（soft が hard を超える）も断る：`ulimit 'memlock' soft limit (18446744073709551615) cannot exceed hard limit (1024)`。docker compose v5.5.1 は、どの負の数も `config` で書いたままに通す。 |
| `inspect` が container の image をどう書くか（opossum：`ps` の IMAGE 列・#2118） | container 1.5.0（2026-10-20、自分の名前 `neko2118…`・`sleep` の container を作って `inspect`→`delete`）。**`configuration.image.reference` に、作ったときの image を完全修飾で持つ**：`docker.io/library/alpine:3.20`（`run docker.io/library/alpine:3.20`）・`docker.io/library/alpine:latest`（`run alpine`、tag なしは `:latest`）。`descriptor` に digest・mediaType・size。**`build -t <name>:latest` で作った local の image は修飾されない**：reference は `<name>:latest` のまま。opossum は compose の解決値と runtime の reference を同じ綴りに直して比べ（`alpine`・`library/alpine:latest`・`docker.io/library/alpine:latest` は同じ）、違うときだけ runtime の reference を出す（`docker.io/` を除き、`library/` は 1 段の名前のときだけ除く：`docker.io/library/foo/bar` は `library/foo/bar`）。`index.docker.io/library/alpine:3.20` は書いたままの綴りで持つ（reference も同じ）。**既知の差**：tag と digest の両方を書いた file で digest が同じなら、reference に tag が無いので file の綴り（`ps` を打った時点の tag）が残り、docker compose は up のときの tag を出す。**tag と digest の両方を書くと tag は捨てられる**：`run alpine:3.20@sha256:…` の reference は `docker.io/library/alpine@sha256:…`（2026-10-20、独立レビューと #2126 の測定）。`docker.io/alpine:3.20`（`library/` なし）は reference では `docker.io/library/alpine:3.20`。fake の守り：3 本の fake は run の image を覚えて同じ形で返す（`internal/shimcontract` の行）。orchestrator の fakeshim の `INSPECT_IMAGE` は上書き、`INSPECT_IMAGE_NONE` は image を言わない runtime（実機には無い枝）。 | 自分の名前で `run -d`→`inspect`→`delete -f`、build は `$HOME` の一時 dir で `build -t`→`image delete` |

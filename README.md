# nais-cli

국가과학AI연구센터(NAIS, National AI Institute for Science)를 주제로 만든 터미널 도구 **데모**입니다. 과학 AI 플랫폼을 터미널에서 관리한다면 어떤 모습일지 화면과 명령 구조로 보여 줍니다.

![nais 첫 화면](assets/home.png)

> [!IMPORTANT]
> 데모이므로 명령은 실제로 실행되지 않고, 서버에도 연결하지 않습니다.
> 로그인 화면에 입력한 값은 저장하거나 전송하지 않습니다. 그래도 실제 비밀번호는 입력하지 마십시오.

## 소개

- **화면(TUI)과 명령(CLI):** `nais`만 실행하면 메뉴 화면이 열리고, `nais skill list`처럼 명령을 바로 입력할 수도 있습니다.
- **단계별 도움말:** 모든 명령에서 `--help`를 쓸 수 있습니다.
- **한국어와 영어:** 기본은 한국어이고 `e`로 바꿉니다.
- **로고 4종, 테마 6종:** 화면에서 단축키로 바꾸면 다음 실행에도 유지됩니다.
- **AI 에이전트 지원:** 모든 명령이 `--json` 출력을 지원합니다.

## 설치

[Go](https://go.dev/dl/) 1.24.2 이상이 필요합니다.

```sh
git clone https://github.com/lagrion/nais-cli.git
cd nais-cli
go build -o nais .
./nais
```

Windows에서는 `go build -o nais.exe .`로 빌드하고 `.\nais.exe`로 실행합니다.

어디서나 `nais`로 실행하려면 빌드한 파일을 `PATH`에 있는 폴더로 옮깁니다. macOS와 Linux의 예시입니다.

```sh
sudo install -m 755 nais /usr/local/bin/nais
```

지우려면 그 파일과 사용자 설정 폴더의 `nais-cli/`를 삭제합니다.

## 사용법

| 명령 | 설명 |
|---|---|
| `nais` | 메뉴 화면 열기 |
| `nais --help` | 전체 도움말 |
| `nais skill --help` | 명령별 도움말 |
| `nais tree` | 전체 명령을 트리로 출력 |
| `nais logos` | 로고 전체 출력 |
| `nais --lang en --help` | 영어로 출력 |
| `nais skill list --scope mine` | 명령 직접 입력(데모 안내만 출력) |

### 단축키

| 키 | 동작 |
|---|---|
| `↑` `↓` 또는 `l` `k` | 위, 아래로 이동 |
| `→` `←` 또는 `;` `j` | 펼치기, 접기 |
| `Enter` | 선택 |
| `?` / `h` | 선택한 명령 도움말 / 전체 도움말 |
| `o` | 다음 로고 |
| `g` | 로고 전체 보기 |
| `t` | 테마 바꾸기(기본 파스텔 다크, 다크, 라이트, 먹, 파스텔 라이트, 네이비) |
| `e` | 한국어, 영어 바꾸기(기본 한국어) |
| `Esc` | 뒤로 |
| `q` 또는 `Ctrl+C` | 종료(로그인 화면에서는 `Ctrl+C`만) |

한글 입력 상태에서도 같은 자리의 키가 그대로 동작합니다(예: `q`와 `ㅂ`).

고른 로고, 테마, 언어는 사용자 설정 폴더의 `nais-cli/`에 저장됩니다.

## 화면

메뉴에서 `?`를 누르면 선택한 명령의 도움말이 열립니다.

![skill 명령 도움말](assets/help.png)

`g`를 누르면 로고를 한눈에 보고 고를 수 있습니다.

![로고 전체 보기](assets/logos.png)

`t`로 테마를 바꿉니다. 아래는 라이트 테마입니다.

![라이트 테마](assets/light.png)

## 명령 구조

[GitHub CLI](https://cli.github.com)처럼 `nais <대상> <동작>` 형식입니다.

```
nais
│
│  핵심 명령
├─ auth        login logout status
├─ research    create list view resume delete
├─ agent       create list view watch cancel
├─ chat        create list view delete
├─ skill       search preview install list publish update delete
├─ model       list view set-default
│
│  연구 명령
├─ experiment  run list view watch cancel
├─ paper       search view create export
├─ dataset     search list view upload download
├─ artifact    list view download delete
│
│  추가 명령
├─ wiki        list view create edit
├─ key         create list delete
├─ config      list get set
└─ usage       view

명령 14 · 하위 명령 56
```

## AI 에이전트에서 쓰기

Claude Code, Codex 같은 에이전트가 쓰기 쉽게 만들었습니다. 자세한 규칙은 [AGENTS.md](AGENTS.md)에 있고, `nais help agents`로도 볼 수 있습니다.

```sh
nais tree --json                       # 전체 명령, 인수, 옵션
nais skill list --scope mine --json    # 결과를 JSON으로 출력
```

- 결과는 stdout, 오류는 stderr에 JSON으로 나옵니다. 오류에는 코드와 추천 명령이 들어 있습니다.
- 터미널이 아니면 화면을 열지 않고 도움말을 출력합니다.
- 입력을 기다리며 멈추지 않습니다. `--json`을 쓰거나 터미널이 아닐 때 삭제하려면 `--yes`가 필요합니다.
- 데모이므로 명령 결과에는 항상 `"executed": false`가 들어갑니다.

## 고치기

- **명령:** `commands.txt`를 고치고 다시 빌드합니다. 형식은 파일 맨 위에 있습니다.
- **로고:** `logo-art/`의 JSON 또는 `logo.go`의 `logos`를 고칩니다.
- **테마:** `theme.go`의 `themes`에 추가합니다. 배경과의 대비가 부족하면 테스트가 실패합니다.
- **언어:** 화면 문구는 `tr("한국어", "English")`, 이름표는 `한국어 / English` 형식으로 적습니다.

```sh
go test ./...
```

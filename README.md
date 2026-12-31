# nais-cli

국가과학AI연구센터(NAIS, National AI Institute for Science)를 주제로 만든 터미널 도구 **데모**입니다. 과학AI통합플랫폼을 터미널에서 관리한다면 어떤 모습일지 화면과 명령 구조로 보여 줍니다.

![nais 첫 화면](assets/home.png)

> [!IMPORTANT]
> 데모이므로 명령은 실제로 실행되지 않고, 서버와 통신하지 않습니다. 예외로 터미널의 `auth login`은 예시 코드를 클립보드에 복사하고 로그인 페이지를 브라우저로 엽니다.
> 로그인 화면에 입력한 값은 저장하거나 전송하지 않습니다. 그래도 실제 토큰은 입력하지 마십시오.

## 소개

- **화면(TUI)과 명령(CLI):** `nais`만 실행하면 메뉴 화면이 열리고, `nais skill list`처럼 명령을 바로 입력할 수도 있습니다.
- **단계별 도움말:** 모든 명령에서 `--help`를 쓸 수 있습니다.
- **한국어와 영어:** 기본은 한국어이고 `e`로 바꿉니다.
- **로고 4종, 테마 6종:** 화면에서 단축키로 바꾸면 다음 실행에도 유지됩니다.
- **AI 에이전트 지원:** 모든 명령이 `--json` 출력을 지원합니다.

## 왜 CLI인가

웹 화면은 사람이 보면서 하나씩 누를 때 편합니다. `nais`는 웹 화면만으로는 하기 어려운 **자동화와 연결**을 맡습니다.

> 아래는 `nais`가 지향하는 사용 방식을 보여 주는 **설계 예시**입니다. 지금 데모가 하는 일은 명령 찾기, 형식 검사, JSON 응답까지입니다. 목록, ID, 로그는 나오지 않고 `watch`도 바로 끝납니다.

| 하려는 일 | 웹 화면 | `nais` |
|---|---|---|
| AI 에이전트에게 맡기기 | 에이전트가 화면을 읽고 눌러야 함 | 명령과 JSON으로 바로 실행 |
| 같은 작업 반복 | 매번 직접 클릭 | 스크립트로 한 번에 처리 |
| 내 컴퓨터의 파일, 코드와 연결 | 파일을 골라 올리고 내려받기 | 작업 폴더에서 바로 사용 |
| 정해진 시간에 실행 | 웹에서 제공하는 기능 안에서만 가능 | cron, CI 등 쓰던 도구로 실행 |
| 원격 서버에서 작업 | 브라우저가 필요함 | SSH 터미널에서 실행 |
| 작업 과정 남기기 | 클릭한 순서를 따로 적어야 함 | 명령을 스크립트로 저장해 다시 실행 |

### AI 에이전트가 연구 과정을 관리

Claude Code나 Codex에 이렇게 부탁할 수 있습니다.

> "이 폴더의 결과 데이터를 올리고 실험을 돌려 줘. 끝나면 로그를 보고 논문 초안까지 만들어 줘."

에이전트는 `nais tree --json`으로 쓸 수 있는 명령을 스스로 찾아 차례로 실행합니다. 아래의 `12`와 `31`은 예시 ID입니다.

```sh
nais dataset upload ./result.csv --json
nais experiment run ./experiment.yaml --research 12 --json
nais experiment watch 31 --json          # 끝날 때까지 대기
nais experiment view 31 --log --json     # 로그를 읽고 다음 작업 판단
nais paper create --research 12 --json
```

- **스스로 고침:** 명령이 틀리면 오류 코드를 받아 고칩니다. 비슷한 명령이 있으면 추천도 받습니다.
- **멈추지 않음:** 에이전트가 실행할 때는 질문을 띄우고 기다리지 않습니다.
- **함부로 지우지 않음:** 삭제에는 `--yes`가 필요하고, 에이전트 지침에 먼저 사용자에게 확인하도록 적어 두었습니다.

### 반복 작업을 한 번에

```sh
# 실험 설정 파일을 모두 실행
for f in experiments/*.yaml; do
  [ -f "$f" ] || continue
  nais experiment run "$f" --json
done
```

### 팀의 스킬을 코드처럼 관리

스킬을 Git에서 함께 고치고, 올리기 전에 검사하고, 통과하면 공유합니다.

```sh
# 검사를 통과했을 때만 기관에 공유
nais skill publish ./my-skill --dry-run && nais skill publish ./my-skill --scope org
```

그래프를 살펴보거나 문서를 함께 읽을 때는 웹이 더 편합니다. `--web`을 지원하는 명령은 결과를 웹에서 이어 보도록 설계했습니다.

## 설치

[Go](https://go.dev/dl/) 1.24.2 이상이 필요합니다.

```sh
git clone https://github.com/lagrion/nais-cli.git
cd nais-cli
go build -o nais .
./nais
```

Windows에서는 PowerShell에서 이렇게 합니다.

```powershell
git clone https://github.com/lagrion/nais-cli.git
cd nais-cli
go build -o nais.exe .
.\nais.exe
```

### 어디서나 `nais`로 실행하기

빌드한 파일을 `PATH`에 있는 폴더로 복사합니다. 폴더가 없으면 먼저 만듭니다.

macOS, Linux:

```sh
sudo install -m 755 nais /usr/local/bin/nais
```

Windows(PowerShell, 관리자 권한 필요 없음):

```powershell
Copy-Item nais.exe "$env:LOCALAPPDATA\Microsoft\WindowsApps\nais.exe"
```

이 폴더는 Windows 10과 11에서 기본으로 `PATH`에 들어 있습니다. 새 터미널을 열고 `nais`를 실행합니다.

지우려면 복사한 파일과 아래 설정 폴더를 삭제합니다.

| 운영체제 | 설정 폴더 |
|---|---|
| macOS | `~/Library/Application Support/nais-cli` |
| Linux | `~/.config/nais-cli` (`XDG_CONFIG_HOME`을 쓰면 그 아래) |
| Windows | `%AppData%\nais-cli` |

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
| `q` 또는 `Ctrl+C` | 종료(토큰 입력 칸에서는 `Ctrl+C`만) |

한글 입력 상태에서도 같은 자리의 키가 그대로 동작합니다(예: `q`와 `ㅂ`).

고른 로고, 테마, 언어는 사용자 설정 폴더의 `nais-cli/`에 저장됩니다.

### 로그인

`nais auth login`은 실제 서비스를 가정한 두 가지 방식을 보여 줍니다. 비밀번호는 터미널에 입력하지 않습니다.

- **브라우저:** 일회용 코드가 클립보드에 복사되고, 브라우저에서 그 코드를 승인합니다. 비밀번호와 2차 인증(패스키)은 브라우저에서 끝나고, 터미널은 승인 결과만 받습니다.
- **토큰:** 브라우저를 쓸 수 없는 서버와 자동화에 씁니다. 셸 기록에 남지 않도록 표준 입력으로 넘깁니다.

```sh
nais auth login                            # 화살표로 방식 선택
nais auth login --web                      # 바로 브라우저로 로그인
nais auth login --with-token < token.txt   # 토큰으로 로그인
```

```
? 어떻게 로그인하시겠습니까? 브라우저로 로그인

! 일회용 코드(DEMO-7K4M)를 클립보드에 복사했습니다
  브라우저에서 로그인한 뒤 이 코드를 입력해 주십시오.
Enter를 누르면 브라우저에서 https://lab.nais.re.kr/login 페이지가 열립니다...
✓ 인증이 끝났습니다. (데모: 실제 로그인은 아닙니다)
```

메뉴 화면에서도 같은 순서로 진행합니다.

![브라우저 승인을 기다리는 화면](assets/login.png)

데모에서는 Enter를 누르면 [로그인 페이지](https://lab.nais.re.kr/login)만 브라우저로 엽니다. 코드는 예시이고, 잠시 뒤 승인된 것으로 표시할 뿐 실제로 로그인되지 않습니다. 로그인 페이지에는 이 코드를 넣는 곳이 없습니다. `--with-token`은 표준 입력을 읽지 않으며, 화면에서 입력한 토큰은 비어 있는지만 확인하고 버립니다.

## 화면

메뉴에서 `?`를 누르면 선택한 명령의 도움말이 열립니다.

![skill 명령 도움말](assets/help.png)

`g`를 누르면 로고를 한눈에 보고 고를 수 있습니다.

![로고 전체 보기](assets/logos.png)

`t`로 테마를 바꿉니다. 아래는 라이트 테마입니다.

![라이트 테마](assets/light.png)

## 명령 구조

모든 명령은 `nais <대상> <동작>` 형식입니다.

```
nais
│
│  연구
├─ research    create list view resume delete
├─ experiment  run list view watch cancel
├─ paper       search view create export
├─ dataset     search list view upload download
├─ artifact    list view download delete
├─ wiki        list view create edit
│
│  AI 도구
├─ agent       create list view watch cancel
├─ chat        create list view delete
├─ skill       search preview install list publish update delete
├─ model       list view set-default
│
│  계정과 설정
├─ auth        login logout status
├─ key         create list delete
├─ config      list get set
└─ usage       view

명령 14 · 하위 명령 56
```

## AI 에이전트에서 쓰기

Claude Code, Codex 같은 에이전트가 쓰기 쉽게 만들었습니다. 자세한 규칙은 [AGENTS.md](AGENTS.md)에 있고, `nais help agents`로도 볼 수 있습니다.

```sh
nais tree --json                       # 명령, 인수, 옵션 목록
nais skill list --scope mine --json    # 결과를 JSON으로 출력
```

- 결과는 stdout, 오류는 stderr에 JSON으로 나옵니다. 오류에는 코드가 있고, 비슷한 명령이 있으면 추천도 들어 있습니다.
- 터미널이 아닌 곳에서 `nais`만 실행하면 화면을 열지 않고 도움말을 출력합니다.
- `--json`을 쓰거나 터미널이 아니면 입력을 기다리지 않습니다. `--json`을 쓰거나 터미널이 아닐 때 삭제하려면 `--yes`가 필요합니다.
- 데모이므로 명령이 성공하면 결과에 항상 `"executed": false`가 들어갑니다.

### 에이전트용 스킬

[`skills/nais-cli`](skills/nais-cli/SKILL.md)는 에이전트에게 `nais` 사용법을 알려 주는 스킬입니다(영어). 명령을 찾는 방법, 먼저 물어봐야 하는 작업, 오류 처리, 자주 쓰는 작업 순서가 들어 있습니다. 쓰려는 프로젝트의 스킬 폴더로 복사합니다.

```sh
# Claude Code
mkdir -p <프로젝트>/.claude/skills && cp -R skills/nais-cli <프로젝트>/.claude/skills/

# Codex
mkdir -p <프로젝트>/.agents/skills && cp -R skills/nais-cli <프로젝트>/.agents/skills/
```

## 고치기

- **명령:** `commands.txt`를 고치고 다시 빌드합니다. 형식은 파일 맨 위에 있습니다.
- **로고:** `logo-art/`의 JSON 또는 `logo.go`의 `logos`를 고칩니다.
- **테마:** `theme.go`의 `themes`에 추가합니다. 배경과의 대비가 부족하면 테스트가 실패합니다.
- **언어:** 화면 문구는 `tr("한국어", "English")`, 이름표는 `한국어 / English` 형식으로 적습니다.

```sh
go test ./...
```

## 라이선스

코드는 [MIT 라이선스](LICENSE)로 배포합니다.

국가과학AI연구센터(NAIS)와 과학AI통합플랫폼의 명칭, 로고, 심볼은 MIT 라이선스 대상이 아닙니다. 이에 대한 권리는 각 권리자에게 있습니다.

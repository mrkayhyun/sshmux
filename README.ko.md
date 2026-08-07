# sshmux

[English](./README.md) · **한국어**

`~/.ssh/config`의 여러 호스트에 **tmux 분할 화면**으로 한 번에 접속하고,
접속 직후 원하는 폴더로 이동(`cd`)하거나 명령을 자동 실행할 수 있는 CLI 도구입니다.

- 🔍 **퍼지 다중선택 피커** — 기존 `~/.ssh/config`에서 호스트를 골라 접속 (Bubble Tea TUI)
- 🧩 **분할 화면** — 호스트당 한 칸(pane), 원하는 tmux 레이아웃으로 배치
- 📂 **접속 후처리** — 폴더 이동 + 명령 실행 후 대화형 셸 유지
- 📇 **그룹** — 호스트 묶음 + 후처리를 이름 붙인 그룹으로 저장 (YAML 프로필)
- 🔒 **비침습** — 당신의 `~/.ssh/config`는 절대 수정하지 않음

```
┌──────────────┬──────────────┐
│ web-1        │ web-2        │   ← ssh -t web-1 'cd /srv/app; git pull; exec $SHELL -l'
│ /srv/app $   │ /srv/app $   │
├──────────────┴──────────────┤
│ db-primary                  │
│ postgres@… $                │
└─────────────────────────────┘
```

## 요구사항

- [tmux](https://github.com/tmux/tmux) (`brew install tmux`)
- 빌드 시 Go 1.23+

## 설치

```bash
git clone https://github.com/mrkayhyun/sshmux
cd sshmux
make install          # 빌드 후 /usr/local/bin에 설치 (sudo 필요할 수 있음)
# 또는 Go 사용자: go install github.com/mrkayhyun/sshmux@latest
```

이후 어디서든 `sshmux`로 실행하세요.

## 빠른 시작

```bash
sshmux                 # 호스트를 골라 분할 화면으로 접속 (이게 전부)
sshmux help            # 전체 도움말
```

끝입니다 — `tab`으로 호스트를 고르고 `enter`를 누르면 tmux 분할 화면으로 접속됩니다.
아래 내용은 전부 선택 사항이에요.

## 사용법

```bash
sshmux                 # 인터랙티브 호스트 피커 (퍼지 다중선택)
sshmux <그룹명>         # 저장한 그룹 실행 (단축)
sshmux ls              # ssh config의 호스트 목록
sshmux groups          # 저장한 그룹 목록
sshmux group <이름>     # 저장한 그룹 실행
sshmux init            # 편집용 프로필 파일 생성
sshmux help            # 도움말
```

피커 키: `↑/↓` 이동 · `tab` 선택 · `ctrl+a` 전체선택 · `ctrl+l` 레이아웃 순환 · **`ctrl+s` 선택을 그룹으로 저장** · `enter` 실행 · `esc` 취소

### YAML 편집 없이 그룹 저장

피커에서 원하는 호스트를 `tab`으로 고르고, `ctrl+l`로 레이아웃을 정한 뒤,
`ctrl+s`를 눌러 이름을 입력하세요. 다음부터는 `sshmux <이름>`으로 바로 실행됩니다 —
설정 파일을 손댈 필요가 없어요.

### 플래그

| 플래그 | 기본값 | 설명 |
|---|---|---|
| `--layout` | `tiled` | `tiled` · `even-horizontal` · `even-vertical` · `main-vertical` · `main-horizontal` |
| `--dry-run` | `false` | 실행 대신 생성될 tmux 명령을 출력 |
| `--ssh-config` | `~/.ssh/config` | ssh config 경로 |
| `--config` | `~/.config/sshmux/profiles.yaml` | 프로필 파일 경로 (`$SSHMUX_CONFIG`로 덮어쓰기) |

## 프로필 (그룹, cd, run)

표준 `~/.ssh/config`에는 "여기로 이동" 또는 "접속하면 이 명령 실행" 개념이 없어서,
sshmux는 이를 별도 파일에 둡니다 — [`profiles.example.yaml`](./profiles.example.yaml) 참고:

```yaml
groups:
  prod-web:
    layout: tiled
    hosts:
      - host: web-1        # ~/.ssh/config의 Host 별칭을 참조
        cd: /srv/app
        run: ["git pull", "docker compose ps"]
      - host: web-2
        cd: /srv/app
  db:
    hosts: [db-primary, db-replica]   # 문자열만 = 접속만
```

가장 쉬운 생성 방법:

```bash
sshmux init      # ~/.config/sshmux/profiles.yaml 을 예시 그룹과 함께 생성
```

그 다음 자신의 호스트 별칭(`sshmux ls`로 확인)으로 편집하세요. 아니면 파일은 건드리지 말고
피커에서 `ctrl+s`로 그룹을 만들어도 됩니다.

## 세션 안에서 (친절해진 tmux)

sshmux는 **자체 격리된 tmux 서버**(소켓 `sshmux`)에서 동작합니다. 그래서 아래 설정은
sshmux 세션에만 적용되고, 당신의 기존 tmux 설정·세션·키바인딩은 전혀 건드리지 않습니다.

- **외울 건 딱 하나, `Ctrl-b`.** 누르고 손 뗀 다음 키 하나를 누르면 됩니다.
  화면 하단 **상태바**에 치트시트가 항상 떠 있어요:
  `Ctrl-b 다음  ←↑↓→ 이동 · o 다음칸 · z 전체화면 · d 나가기 · X 전부종료  (또는 exit)`
- **마우스도 켜져 있음** — 칸 클릭으로 포커스, 경계 드래그로 크기조절, 스크롤로 위 내용 보기.
  (키보드만으로도 충분하며, 마우스는 보너스입니다.)

자주 쓰는 동작 (모두 `Ctrl-b` 이후):

| 동작 | 입력 |
|---|---|
| 칸 사이 이동 | `Ctrl-b` 다음 `←` `↑` `↓` `→` |
| 다음 칸 | `Ctrl-b` 다음 `o` |
| 한 칸 전체화면 토글 | `Ctrl-b` 다음 `z` |
| 나가되 전부 유지(detach) | `Ctrl-b` 다음 `d` |
| **모든 칸 한 번에 종료**(확인 물어봄) | `Ctrl-b` 다음 `X` |
| 한 칸만 닫기 | 그 칸에서 `exit` 입력 |

detach 후 다시 들어가려면 `sshmux`를 다시 실행하거나 `tmux -L sshmux attach`.

> `Ctrl-b` prefix가 왜 필요한가요? 각 칸에는 실제 셸이 돌기 때문에, tmux가 일반 키를
> 그냥 가로채면 셸이 그 키를 못 쓰게 됩니다. prefix가 둘 다 살아있게 해주는 장치이고,
> 치트시트 바 덕분에 아무것도 외울 필요가 없습니다.

## 동작 원리

각 칸에서 sshmux는 다음을 실행합니다:

```
ssh -t <host> 'cd <dir>; <cmd1>; <cmd2>; exec $SHELL -l'
```

`exec $SHELL -l` 덕분에 설정 명령이 끝난 뒤에도 대화형 로그인 셸이 유지됩니다. 원격
스크립트는 작은따옴표로 감싸서 `$SHELL`이 원격에서 확장되게 합니다. 칸은 분할 후 매번
재배치하므로 tmux가 공간 부족에 빠지지 않습니다. 모든 것은 전용 tmux 소켓(`-L sshmux`)에서
돌아 당신의 일반 tmux와 격리됩니다. 다른 tmux 안에서 실행하면 세션이 중첩되며, 이때 안쪽
sshmux 세션으로 키를 보내려면 `Ctrl-b`를 두 번 누르세요.

## 로드맵

- [x] 선택을 새 그룹으로 저장 (`ctrl+s`)
- [ ] 모든 칸에 동시 입력 브로드캐스트 (`synchronize-panes` 토글)
- [ ] 피커에서 호스트별 `cd`/`run` 편집
- [ ] WezTerm / iTerm2 네이티브 분할 백엔드
- [ ] Homebrew formula + 사전 빌드 릴리스 바이너리

## 라이선스

MIT

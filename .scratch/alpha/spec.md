# boxdwel 알파 실사용 기준

하나의 변환 절차로 만든 개발용 VM 인스턴스를 프로젝트 하나에만 쓰거나 여러 프로젝트에 걸쳐 계속 사용할 수 있어야 한다. 사용자는 변환할 때 사용 기간을 정할 필요가 없다. OVA를 가져온 뒤의 VM 관리는 [VirtualBox에 맡긴다](../../docs/adr/0001-rootfs-to-ova.md).

## 배포와 호환성

첫 알파는 VirtualBox 7.2 계열을 대상으로 한다. Windows와 Linux용 실행 파일에 boxdwel의 스크립트와 구성 정보를 담는다. 사용자는 VirtualBox, rootfs 이미지와 SSH 공개키를 준비한다. Windows에서 WSL, Docker, Podman을 설치하거나 빌드 스크립트를 직접 실행할 필요가 없어야 한다.

### 빌더 준비

첫 변환에는 인터넷 연결이 필요하다. 입력 검사 후 호스트 CLI가 Alpine 공식 공급원에서 필요한 부팅 파일과 패키지를 내려받아 무결성을 검증하고 로컬에 저장한다. boxdwel에서 미리 조립한 ISO를 배포하지 않는다.

빌더 VM에는 읽기 전용 CD 두 장을 연결한다. 첫 번째는 Alpine 공식 ISO 원본이다. 두 번째는 boxdwel의 부팅 설정과 스크립트, 추가 패키지, 사용자 rootfs와 공개키를 담은 가상 CD(VISO)다. 이 구성으로 [무인 부팅](issues/01-local-builder.md#answer)과 [Ubuntu 디스크 생성 및 SSH 접속](issues/02-offline-workspace.md#answer)을 로컬에서 확인했다. 제품 CLI 연동과 Windows 실부팅 검증은 남아 있다.

이후에는 검증된 캐시가 있으면 네트워크 없이 같은 명령으로 변환한다. 빌더 VM에는 네트워크를 연결하지 않는다. 캐시가 없고 다운로드할 수 없으면 필요한 파일과 연결 조건을 안내하고 중단한다.

### 지원 환경

| 구분 | 공식 지원 목표 | 실험적 지원 목표 |
| --- | --- | --- |
| 호스트 | Windows x86_64 | Linux x86_64 |
| 게스트 입력 | Ubuntu Base amd64 | Alpine 미니 rootfs x86_64 |

호스트와 게스트의 지원 수준은 각각 표시한다. 변환 가능 여부는 입력의 파일 구조와 필요한 구성 요소를 기준으로 판단한다. [실제 검증 기록](map.md#notes)에는 호스트, VirtualBox 버전과 입력 조합을 구분해 남긴다.

### 입력 형식

로컬 파일 하나에 루트 파일시스템을 담은 `.tar`, `.tar.gz`, `.tar.xz`, `.tar.zst`를 지원한다. Docker·OCI 이미지와 WSL 전용 형식의 직접 입력, macOS와 ARM64 지원은 알파 이후에 검토한다.

## 변환 명령

기본 SSH 공개키가 준비돼 있으면 rootfs 이미지 하나만 지정해 변환한다.

```powershell
boxdwel convert ubuntu.tar.gz
```

위 명령은 현재 작업 디렉터리에 `ubuntu.ova`를 만든다. 기존 파일은 덮어쓰지 않는다. 필요한 값만 입력 파일명 뒤에 옵션으로 지정할 수 있다.

```powershell
boxdwel convert ubuntu.tar.gz --user dev --ssh-port 2223 --output mydev.ova
```

| 생략한 옵션 | 기본 동작 |
| --- | --- |
| `--output` | [지원하는 확장자](#입력-형식) 전체를 `.ova`로 바꾸고 명령을 실행한 디렉터리에 저장한다. |
| `--public-key` | 호스트 사용자 홈의 `.ssh/id_ed25519.pub`에서 OpenSSH Ed25519 공개키 한 개를 읽는다. |
| `--user` | `developer` 계정을 만든다. |
| `--hostname` | 지원하는 확장자 전체를 뺀 입력 파일명에서 호스트 이름을 유도한다. |
| `--ssh-port` | 호스트 `127.0.0.1:2222`를 게스트의 TCP 22번 포트로 연결한다. |

예를 들어 `C:\work`에서 `boxdwel convert D:\images\ubuntu.tar.xz`를 실행하면 `C:\work\ubuntu.ova`가 생성되고 호스트 이름은 `ubuntu`가 된다. 개발용 VM의 기본 메모리는 2 GiB이며 디스크는 8 GiB로 동적 할당한다.

### 공개키가 없는 경우

`--public-key`로 경로를 지정하면 해당 파일만 사용한다. 공개키가 없으면 변환을 시작하기 전에 중단하고 확인한 경로와 함께 기존 공개키를 지정하는 방법(`--public-key`)과 새 키를 만드는 방법(`ssh-keygen -t ed25519`)을 안내한다. boxdwel은 키를 자동 생성하지 않으며 [SSH 접속 정책](../../docs/adr/0004-ssh-and-vm-identity.md)에 따라 개인키를 입력받지 않는다.

### 진행 상황과 결과

- 시작할 때 버전, 입력과 출력 경로, 개발 계정을 표시한다.
- 기본 출력은 입력 검사, 빌더 준비, 디스크 생성, 게스트 구성, OVA 내보내기, 임시 자원 정리 순으로 진행 상황을 보여 준다. `--verbose`를 지정하면 상세 로그도 표시한다.
- 성공하면 소요 시간과 OVA 경로를 표시하고, 가져와 부팅한 뒤 사용할 SSH 접속 명령과 권한 관리 도구를 안내한다.
- 실패하면 해당 단계와 원인, 가능한 해결 방법을 기본 출력에 표시한다. 정리 단계까지 실행해도 앞선 실패가 있으면 성공으로 표시하지 않는다.

## 알파의 갱신 범위

호스트는 boxdwel이 함께 검증한 빌더 ISO와 패키지의 **호환 목록**(`manifest.json`)을 사용한다. 목록에는 대상 아키텍처, CLI 호환 정보와 각 파일의 버전, 공식 다운로드 위치, SHA-256이 있어야 한다.

| 상황 | 변환 동작 |
| --- | --- |
| 최초 준비 | 현재 CLI에 맞는 목록으로 공식 파일을 확보한다. 필요한 파일이 모두 검증돼야 빌더 VM을 시작한다. |
| 일반 변환 | 유효한 캐시가 있으면 목록과 파일을 로컬에서 검사하고 온라인 조회를 생략한다. |
| `boxdwel convert ubuntu.tar.gz --refresh` | 캐시가 있어도 최신 호환 목록을 확인한다. 검증된 파일은 재사용하고 새 조합 전체를 검증한 뒤 전환한다. |
| 갱신 실패 또는 취소 | [마지막 정상 캐시를 유지](../../docs/adr/0003-update-scope.md)하고 변환을 중단한다. 다음 일반 변환에서 기존 캐시를 다시 쓸 수 있다. |

게스트의 배포판 패키지는 평소처럼 `apt`, `apk` 등으로 관리한다.

기존 OVA와 VM에 boxdwel이 넣은 커널, BusyBox, Dropbear, 기본 권한 관리 도구의 갱신은 [알파 이후의 과제](map.md#알파-이후)로 미룬다. 알파에서 이 구성 요소들의 새 버전을 사용하려면 해당 버전이 포함된 빌더로 새 OVA를 만들어야 한다.

## 개발 계정의 관리자 권한

[권한 관리 도구 선택 원칙](../../docs/adr/0004-ssh-and-vm-identity.md#권한-관리-도구)에 따라 변환 결과에 실제 사용할 명령을 표시한다. 해당 명령으로 개발 계정이 비밀번호 입력 없이 관리자 권한을 얻고 패키지 관리자를 실행할 수 있어야 한다.

| 입력 상태 | 기대하는 결과 |
| --- | --- |
| 기존 도구와 적용되는 정책을 확인할 수 있음 | 기존 도구를 사용한다. 기존 계정의 권한을 유지하고 새 개발 계정에만 필요한 정책을 추가한다. |
| 권한 관리 도구가 없고 충돌하는 정책도 없음 | 배포판 패키지와 충돌하지 않도록 기본 도구를 제공한다. |
| 기존 설정이 충돌하거나 적용할 도구나 정책을 판별할 수 없음 | 충돌 원인을 안내하고 OVA를 내보내지 않는다. |

## 첫 프로젝트를 빌드하고 작업 이어가기

1. Windows에서 공식 Ubuntu Base amd64 rootfs 이미지를 준비한다.
2. rootfs 이미지와 SSH 공개키를 지정하고 `boxdwel convert` 한 번으로 VirtualBox용 OVA를 만든다.
3. VirtualBox에 OVA를 가져와 부팅한다.
4. 게스트 콘솔을 조작하지 않고 Windows Terminal에서 SSH로 접속한다.
5. 안내받은 권한 관리 도구로 `apt update`를 실행하고 Git과 프로젝트에 필요한 개발 도구를 설치한다. 예를 들어 `sudo`를 안내받았다면 `sudo apt update`를 실행한다.
6. `git clone`으로 실제 프로젝트를 받아 빌드한다.
7. 같은 VM을 재부팅하고 SSH로 다시 접속한다. 설치한 도구와 작업 파일이 남아 있고 같은 프로젝트를 계속 빌드할 수 있어야 한다.

게스트의 패키지 목록 갱신과 프로젝트 다운로드는 SSH로 접속한 뒤에 한다. [공통 부팅 구성 요소를 확보한 뒤 오프라인으로 변환](../../docs/adr/0002-shared-kernel-and-minimal-init.md)할 수 있어야 한다는 조건은 유지한다.

## 첫 공개

2026-12-26에 [소스 저장소](https://github.com/mark4653/boxdwel)를 공개했다. [MIT 라이선스](../../LICENSE)는 boxdwel 자체 코드에 적용한다.

첫 실행 파일은 GitHub 사전 릴리스 `v0.1.0-alpha.1`로 배포할 계획이다. 실행 파일에 포함된 [Go 런타임](https://go.dev/LICENSE)과 외부 의존성의 고지 조건을 확인한다.

| 배포 파일 | 용도 |
| --- | --- |
| `boxdwel-windows-amd64.exe` | Windows x86_64용 CLI |
| `boxdwel-linux-amd64` | 실험적 Linux x86_64용 CLI |
| `manifest.json` | 이 릴리스에서 검증한 공식 파일의 호환 목록 |
| `SHA256SUMS` | 위 세 파일의 SHA-256 체크섬 |

Alpine ISO와 APK, 사용자 rootfs와 OVA, SSH 키, 검증 도구와 로그는 배포 파일에서 제외한다. 한국어 사용 안내에 지원 범위, 첫 다운로드 조건, SSH 접속 방법과 갱신 한계를 명시한다. 번역 자동화는 후속 작업으로 둔다.

동일한 릴리스 후보로 Windows 실사용 검증과 Git 이력 및 배포물의 개인정보·라이선스 점검을 진행한다. 두 결과와 배포 파일을 사용자와 함께 검토한 뒤 릴리스 게시 여부를 결정한다. 빌드나 태그 생성만으로 릴리스를 게시하지 않는다.

## 알파 마일스톤

| 검토 시점 | 이슈 | 완료 기준 |
| --- | --- | --- |
| 사전 실험 완료 | [01 무인 부팅](issues/01-local-builder.md), [02 Ubuntu 디스크](issues/02-offline-workspace.md) | 공식 ISO와 추가 패키지로 Ubuntu에 접속하고 QEMU 재부팅 후 작업을 이어 갔다. |
| A1 공식 파일로 변환 | [03 OVA](issues/03-official-ova.md), [04 최초 준비](issues/04-first-download.md), [05 갱신](issues/05-refresh.md) | CLI가 공식 파일을 확보해 OVA를 만든다. 오프라인 재사용과 갱신 실패 후 복구를 확인한다. |
| A2 터미널 개발 환경 | [06 단축 명령](issues/06-convert-defaults.md), [07 입력 형식](issues/07-rootfs-formats.md), [08 기본 도구](issues/08-default-privileges.md), [09 기존 도구](issues/09-existing-privileges.md), [10 결과 안내](issues/10-conversion-output.md) | 지원 형식의 rootfs 하나로 변환하고 안내받은 SSH와 관리자 명령을 실행한다. 기존 계정과 정책을 보존한다. |
| A3 릴리스 후보 | [11 자동 검사](issues/11-ci.md), [12 후보 패키징](issues/12-release-candidate.md) | 반복 검사를 자동화하고 같은 리비전에서 두 실행 파일, 호환 목록, 체크섬과 사용 안내를 준비한다. |
| A4 공개 전 검토 | [13 Windows 실사용](issues/13-windows-workflow.md), [14 공개 점검](issues/14-public-review.md) | Windows에서 실제 프로젝트를 빌드하고 재부팅 후 이어 간 결과와 공개 점검 결과를 함께 검토한다. |

마일스톤은 사용자와 결과를 검토하는 시점이다. 작업 순서는 [알파 작업 지도](map.md)와 각 이슈의 선행 조건을 따른다.

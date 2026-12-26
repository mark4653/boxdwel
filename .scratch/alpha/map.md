# 알파 작업 지도

## Notes

[알파 마일스톤](spec.md#알파-마일스톤)은 검토 시점이다. 구현 순서는 각 이슈의 `Blocked by`를 따른다. 선행 조건을 충족한 미완료·미배정 이슈 중 번호가 가장 작은 작업부터 시작한다.

- [03 공식 파일 변환](issues/03-official-ova.md)과 [06 단축 명령](issues/06-convert-defaults.md)은 지금까지의 실험 결과만으로 시작할 수 있다.
- 03을 마치면 [04 최초 준비](issues/04-first-download.md), [08 기본 도구](issues/08-default-privileges.md), [09 기존 도구](issues/09-existing-privileges.md), [11 자동 검사](issues/11-ci.md)를 각각 진행할 수 있다. [05 갱신](issues/05-refresh.md)은 04, [07 입력 형식](issues/07-rootfs-formats.md)은 06에 의존한다.
- 04·06·08·09의 동작을 [10 결과 안내](issues/10-conversion-output.md)로 연결한다. 05·07·10이 끝나면 [12 릴리스 후보](issues/12-release-candidate.md)를 준비한다.
- 같은 후보로 [13 Windows 실사용](issues/13-windows-workflow.md)과 [14 공개 점검](issues/14-public-review.md)을 병행한다. Windows 검증은 공유 폴더를 통해 한 번에 요청한다.

### 프로토타입 검증 기록

- [Windows x86_64와 VirtualBox 7.2.22](../builder-iso/issues/06-windows-roundtrip.md#answer)에서 M3 빌더와 Ubuntu Base 24.04.5 amd64 `.tar.gz`로 OVA 생성, 두 번의 가져오기, SSH, sudo와 `apt-get check`를 확인했다.
- [Linux x86_64의 M4 검사](../builder-iso/issues/07-portability-recovery.md#answer)에서는 VBoxManage 7.2.20과 QEMU를 조합해 Ubuntu Base를 변환했다. Ubuntu Base와 Alpine 미니 rootfs의 부팅은 QEMU에서 확인했다. Linux VirtualBox 실부팅과 `.tar`, `.tar.xz`, `.tar.zst` 변환은 미검증이다.
- [Linux 실험](../builder-iso/issues/04-convert-cli.md#comments)에서 전송한 패키지로 make를 설치하고 QEMU 재부팅 후 도구와 파일이 남아 있음을 확인했다.
- Windows에서 `apt update`, 개발 도구 설치, Git 저장소 복제, 실제 빌드와 동일 VM 재부팅까지 이어지는 흐름은 아직 검증하지 않았다. [검증 지침](../../docs/agents/development.md)에 따라 호스트 검사는 한 번에 묶는다.
- [현재 CLI](../../internal/convert/config.go)는 `--rootfs`, `--public-key`, `--output`을 모두 요구한다. [Windows 검사 도구](../../prototype/windows-check/main.go)도 이 형식을 사용한다. 아래 단축 명령과 출력 방식은 알파의 구현 목표다.
- 현재 입력 검사는 gzip 압축을 전제하고 [VISO 구성](../../internal/convert/build.go)과 [빌더](../../prototype/builder-iso/init)가 `rootfs.tar.gz`라는 파일명을 공유한다. 추가 형식을 구현할 때 입력 검사부터 전개까지 함께 확인한다.
- Ubuntu Base 24.04.5 amd64와 Alpine 미니 rootfs 3.25.1 x86_64 원본 목록에는 `sudo`, `sudo-rs`, `doas` 실행 파일과 해당 정책 파일이 없었다. [현재 빌더](../../prototype/builder-iso/make-runtime)는 자체 sudo를 복사한다. [경로 충돌 검사](../../prototype/builder-iso/init)는 기존 `/usr/bin/sudo`나 `/etc/sudoers`가 있으면 중단하지만 `doas`만 있는 입력에서는 별도 sudo가 추가될 수 있다.

## Decisions-so-far

- 사용 기간과 관계없이 같은 방식으로 OVA를 만든다.
- [변환 명령](spec.md#변환-명령)은 `boxdwel convert ubuntu.tar.gz`로 시작한다. 기본 출력 위치는 현재 작업 디렉터리다. 공개키가 없으면 키 생성과 경로 지정 방법을 안내하고 중단한다.
- [진행 상황과 결과](spec.md#진행-상황과-결과)는 단계별로 표시하고 상세 로그는 `--verbose`로 제공한다.
- [알파 실사용 기준](spec.md)은 첫 프로젝트를 빌드하고 재부팅한 뒤 같은 VM에서 작업을 이어가는 것이다.
- [첫 알파](spec.md#배포와-호환성)는 VirtualBox 7.2 계열을 대상으로 Windows 및 Linux x86_64 실행 파일을 배포한다. Windows와 Ubuntu Base를 우선 지원하고 Linux 호스트와 Alpine 입력은 실험 대상으로 둔다.
- [빌더 준비](spec.md#빌더-준비)는 자체 스크립트와 구성 정보를 실행 파일에 담고, 첫 변환 시 Alpine 공식 파일을 직접 받아 호스트에서 검증한 뒤 캐시하는 방식을 우선한다. [01 무인 부팅 실험](issues/01-local-builder.md#answer)에서 공식 ISO와 두 번째 CD만으로 스크립트 실행과 입력 누락 판정을 확인했다.
- [02 오프라인 디스크 실험](issues/02-offline-workspace.md#answer)에서 공식 Alpine ISO와 추가 패키지 22개로 Ubuntu Base를 전개하고 QEMU에서 SSH 접속과 재부팅 후 작업 보존까지 확인했다. 기존 M4 빌더는 새 경로가 CLI와 Windows에서 검증될 때까지 유지한다.
- [입력 형식](spec.md#입력-형식)은 `.tar`, `.tar.gz`, `.tar.xz`, `.tar.zst`다. 같은 이름의 rootfs는 압축 방식과 관계없이 기본 출력 파일명과 호스트 이름이 같다.
- 호스트 CLI는 OVA 생성까지 담당한다. [알파의 갱신 범위](spec.md#알파의-갱신-범위)는 새 OVA용 공통 부팅 구성 요소까지다. 게스트의 배포판 패키지는 기존 패키지 관리자로 관리한다.
- [개발 계정의 관리자 권한](spec.md#개발-계정의-관리자-권한)은 기존 도구로 제공하고 실제 사용할 명령을 안내한다. 도구가 없을 때만 기본 도구를 제공한다. 기존 정책과 충돌하거나 판단할 수 없으면 변환을 중단한다.
- 기본 도구는 `sudo`를 우선 검토한다. 배포판 패키지와의 충돌을 피하기 위해 boxdwel이 제공하는 프로그램과 설정을 `/opt/boxdwel` 아래로 분리하는 방향을 잡았다.
- [프로토타입 검토](../builder-iso/issues/08-merge-review.md#answer)를 마치고 `0ff39c4`를 `main`에 통합했다. [협업 절차](../../docs/agents/development.md#브랜치와-협업)에 따라 이후에는 작업별 단기 브랜치를 쓴다. [자동화 계획](../../docs/agents/development.md#검증과-빌드-자동화-계획)에 따라 반복 검사는 GitHub Actions에서 실행하고 릴리스 후보는 Windows VirtualBox에서 일괄 검증한다.
- boxdwel은 함께 검증한 ISO와 패키지의 [호환 목록](spec.md#알파의-갱신-범위)을 제공한다. `--refresh`는 최신 호환 조합을 조회하고, 전체 검증을 마쳐야 캐시를 교체한다. 실패하면 변환을 중단하고 마지막 정상 캐시를 보존한다.
- [소스 공개](issues/14-public-review.md#comments)를 마쳤다. 자체 코드에는 [MIT 라이선스](../../LICENSE)를 적용한다. [첫 알파 릴리스](spec.md#첫-공개)는 Windows 결과와 Git 이력·배포물 점검을 함께 검토한 뒤 게시 여부를 결정한다.

## Fog

- `sudo`의 설정과 플러그인을 분리한 상태에서 관리자 명령이 동작하고 이후 배포판 패키지 설치와 충돌하지 않는지 확인한다. 기존 도구를 사용할 때는 [sudo-rs의 설정 차이](https://github.com/trifectatechfoundation/sudo-rs/blob/main/README.md#differences-from-original-sudo)와 [OpenDoas의 정책 우선순위](https://man.archlinux.org/man/extra/opendoas/doas.conf.5.en)를 확인한다.
- [현재 CLI](../../internal/boot/store.go)는 자체 빌더 ISO 하나를 기준으로 캐시와 갱신을 처리한다. [05](issues/05-refresh.md)에서 사전 릴리스의 호환 목록 조회 경로, 신뢰할 출처, 공식 파일이 교체되거나 사라진 경우의 실패 처리를 검증한다.

## 알파 이후

기존 OVA와 VM에 boxdwel이 제공한 구성 요소를 갱신하는 기능은 [ADR-0003](../../docs/adr/0003-update-scope.md)에 따라 알파 범위에서 제외한다. 게스트 안에서 명령을 실행하는 방식과 호스트에서 OVA나 VM에 적용하는 방식은 후속 작업에서 검토한다.

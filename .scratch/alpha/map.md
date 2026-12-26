# 알파 작업 지도

## Notes

- [Windows 프로토타입 검증](../builder-iso/issues/06-windows-roundtrip.md#answer)에서 Ubuntu Base의 OVA 생성, 두 번의 가져오기, SSH, sudo와 `apt-get check`를 확인했다.
- [Linux 실험](../builder-iso/issues/04-convert-cli.md#comments)에서 전송한 패키지로 make를 설치하고 QEMU 재부팅 후 도구와 파일이 남아 있음을 확인했다.
- Windows에서 `apt update`, 개발 도구 설치, Git 저장소 복제, 실제 빌드와 동일 VM 재부팅까지 이어지는 흐름은 아직 검증하지 않았다. [검증 지침](../../docs/agents/development.md)에 따라 호스트 검사는 한 번에 묶는다.
- Ubuntu Base 24.04.5 amd64와 Alpine 미니 rootfs 3.25.1 x86_64 원본 목록에는 `sudo`, `sudo-rs`, `doas` 실행 파일과 해당 정책 파일이 없었다. [현재 빌더](../../prototype/builder-iso/make-runtime)는 자체 sudo를 복사한다. [경로 충돌 검사](../../prototype/builder-iso/init)는 기존 `/usr/bin/sudo`나 `/etc/sudoers`가 있으면 중단하지만 `doas`만 있는 입력에서는 별도 sudo가 추가될 수 있다.

## Decisions-so-far

- 사용 기간과 관계없이 같은 방식으로 OVA를 만든다.
- [알파 실사용 기준](spec.md)은 첫 프로젝트를 빌드하고 재부팅한 뒤 같은 VM에서 작업을 이어가는 것이다.
- [배포와 호환성](spec.md#배포와-호환성)은 빌더 ISO를 내장한 단일 실행 파일과 입력의 파일 구조를 기준으로 한다. 우선 지원 대상은 Ubuntu Base이고 Alpine은 실험 대상이다.
- 호스트 CLI는 OVA 생성까지 담당한다. 기존 VM의 공통 부팅 구성 요소는 사용자가 게스트 안에서 직접 갱신할 수 있도록 설계한다.
- [개발 계정의 관리자 권한](spec.md#개발-계정의-관리자-권한)은 기존 도구로 제공하고 실제 사용할 명령을 안내한다. 도구가 없을 때만 기본 도구를 제공한다. 기존 정책과 충돌하거나 판단할 수 없으면 변환을 중단한다.

## Fog

- [ADR-0004](../../docs/adr/0004-ssh-and-vm-identity.md#권한-관리-도구)에 따라 기본 도구의 종류와 설치 위치를 정한다. 사용자가 나중에 배포판 패키지를 설치하는 경우도 고려한다. 기존 도구를 사용할 때는 [sudo-rs의 설정 차이](https://github.com/trifectatechfoundation/sudo-rs/blob/main/README.md#differences-from-original-sudo)와 [OpenDoas의 정책 우선순위](https://man.archlinux.org/man/extra/opendoas/doas.conf.5.en)를 확인한다.
- [현재 온라인 갱신 경로](../../internal/boot/store.go)는 GitHub의 최신 정식 릴리스를 가리킨다. [GitHub의 최신 릴리스 조회](https://docs.github.com/en/rest/releases/releases#get-the-latest-release)는 사전 릴리스를 제외한다. 알파 빌더의 공급 경로와 캐시 선택 기준을 정한다.
- [ADR-0003](../../docs/adr/0003-update-scope.md)은 공통 커널을 갱신하려면 새 OVA를 만들도록 정했다. 기존 VM 안에서 갱신할 범위에 커널을 포함할지, 게스트 패키지와 빌더가 제공한 파일의 갱신을 각각 누가 담당할지 정한다.

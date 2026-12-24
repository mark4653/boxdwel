# 두 번째 rootfs 호환성과 중단 복구 확인

Status: resolved
Type: prototype
Blocked by: 03, 05

Alpine rootfs에서도 공통 부팅 절차로 개발을 시작할 수 있으며, 변환이 중단되어도 기존 작업을 유지할 수 있는가?

## 판정 기준

- QEMU에서 Alpine rootfs로 첫 부팅, SSH 접속, 관리 작업과 재부팅을 확인한다. Ubuntu와 다른 점 및 지원하지 못하는 동작을 기록한다.
- 디스크 구성 중 작업을 중단하고 원본과 기존 결과물 보존 및 임시 자원 정리를 확인한다. 캐시 갱신 실패는 05의 유효한 검증 결과를 재사용한다.
- 로컬에서 확인한 조합과 Windows에서 확인한 조합을 구분해 지원 범위를 정리한다. 실제 검증에서 드러난 별도 호환성 문제는 후속 이슈로 남긴다.

## Comments

- Windows 검증은 M3의 [이슈 06](06-windows-roundtrip.md)으로 분리했다. 이 브랜치에서는 [Alpine 3.25.1 공식 미니 rootfs](https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/)를 같은 빌더로 부팅하고 실패한 파일 구성 조건을 찾아본다.
- 중단 복구는 이번 실행에서 생성한 디스크에 파티션과 파일이 기록되는 중에 취소한 뒤 원본·기존 산출물·사용자 VM과 캐시 보존 여부를 확인한다. 캐시 갱신 실패 검사는 05의 통과 결과를 사용한다.
- Alpine 미니 rootfs의 SHA-256은 `b1382140c8e6c1b83d2aa7a1e2f1ea96d049110e9e75f79ea64af63ec0fa5a53`이다. M3에서 `BOXDWEL INVALID_LAYOUT`으로 거부됐다. `/etc/gshadow`가 없고 `/etc/inittab`과 musl 로더가 이미 있는 파일 구성을 반영했다. 배포판 이름으로 동작을 구분하지 않는다.
- SSH와 sudo가 성공해도 `sudo apk`에서 명령을 찾지 못했다. 관리자 명령 검색 경로에 `/sbin`을 포함하자 `sudo -n apk info --installed busybox`가 성공했다. Alpine에서 첫 부팅, SSH, 미등록 키와 비밀번호 거부, 재부팅 후 파일·호스트 키·머신 ID 보존까지 57.07초가 걸렸다.
- Ubuntu Base에서 기존 musl을 가진 입력과 같은 방식으로 라이브러리를 분리하자 sudo 플러그인이 `libz.so.1`을 찾지 못했다. 로더가 없는 경우에만 musl의 검색 경로를 함께 설치해 해결했다. 최종 `builder.iso`의 SHA-256은 `0864370f1412ac8d71a723c345f153d4bc98ad961d5a8f908809dbb388c7a43a`다. 같은 ISO에서 Alpine은 59.72초, Ubuntu Base는 60.92초에 각 2회 부팅과 SSH 검사를 통과했다. 잘못된 입력 4개도 거부했다.
- 실제 CLI로 만든 VDI 크기가 18 MiB에 이르렀을 때 SIGINT를 보냈다. 원본, 출력과 별도 VM은 보존됐지만 VirtualBox의 DVD 목록에서 임시 경로가 즉시 사라지지 않았다. 빈 VM에 두 DVD만 연결해 재현했다. `unregistervm --delete` 뒤에도 두 항목이 남았고 `closemedium dvd`로 해제됐다. 취소·비정상 종료·성공 신호 누락에도 같은 정리를 적용했다.
- 수정 후 Linux의 VBoxManage 7.2.20과 QEMU를 조합해 VDI가 18 MiB일 때 다시 취소했다. 원본, 기존 OVA, 작업 중 같은 경로에 새로 생긴 파일, 별도 VM 설정, 키와 캐시가 모두 보존됐다. 임시 VM, 하드 디스크, DVD 등록과 작업 폴더는 즉시 사라졌다.
- VDI를 만든 뒤 첫 `storageattach`만 실패시키면 연결하지 못한 디스크가 목록에 남았다. `5b5c935`에서 해제 처리를 추가하고 격리된 프로필의 실제 VBoxManage로 VM·하드 디스크·DVD 목록이 실행 전과 일치함을 확인했다. `go test ./...`와 Linux 및 Windows amd64 대상 `go vet ./...`가 통과했다. 갱신 실패 시 이전 캐시 보존은 [05의 결과](05-boot-cache.md#answer)를 사용했다.
- 공통 빌더와 정리 수정을 포함한 `08a1926`을 Linux와 Windows amd64용으로 빌드했다. Linux에서 [06과 같은 방식](06-windows-roundtrip.md#comments)으로 실행한 `dist/m4/results-4182005024/summary.json`에서 9단계가 모두 통과했다. Ubuntu Base 변환은 117.94초, 두 번의 가져오기와 SSH 검사는 총 41.55초가 걸렸다. 종료 직후 격리한 VirtualBox 프로필의 VM·하드 디스크·DVD 목록이 모두 비었다.

## Answer

2026-12-24에 [같은 빌더 ISO](../../../prototype/builder-iso/README.md)로 Ubuntu Base 24.04.5와 Alpine 미니 rootfs 3.25.1의 x86_64 부팅, SSH, sudo, 패키지 관리자 실행과 재부팅 후 작업 보존을 QEMU에서 확인했다. 입력에 따라 파일 구조만 확인한다. 기존 sudo와 충돌하는 입력과 systemd 서비스는 지원하지 않는다. 중단 시 원본·기존 VM·출력·캐시 보존을 확인했다. [작업 지도](../map.md#decisions-so-far)에 기록한 [06의 Windows 검증](06-windows-roundtrip.md#answer)은 M3 빌더와 Ubuntu Base로 통과했다. Windows에서 M4 빌더와 Alpine은 시험하지 않았다.

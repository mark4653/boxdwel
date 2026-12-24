# 빌더 ISO와 개발용 VM 부팅 실험

Ubuntu Base를 빈 가상 디스크에 전개하고 두 CD를 분리한 뒤 그 디스크로 새 VM을 부팅한다. 로컬 QEMU TCG에서 BIOS 부팅을 검증한다. [M1 빌더 실험](../../.scratch/builder-iso/issues/01-unattended-boot.md#answer)의 시리얼 판정과 무인 종료 방식을 이어 쓴다.

## 실행

Linux x86_64에서 Go 1.22 이상, 루트리스 Podman, curl을 사용한다. 저장소 루트에서 [Ubuntu Base 원본](https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/)을 한 번 내려받는다.

```sh
mkdir -p downloads
curl -fL --output-dir downloads -O https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/ubuntu-base-24.04.5-base-amd64.tar.gz
./prototype/builder-iso/run.sh
```

실행 스크립트는 입력 복사본을 [Ubuntu의 SHA256SUMS](https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/SHA256SUMS)에 기록된 값과 대조한다. 이 실험은 위 파일 하나만 받는다. 첫 컨테이너 빌드에는 인터넷 연결이 필요하다. 실행 중에는 컨테이너의 외부 네트워크를 끈다.

## 디스크 구성

- Alpine 공식 이미지의 다이제스트를 고정하고 `apk`의 [기본 신뢰 키](https://man.archlinux.org/man/apk-keys.5.en)로 검증한 `linux-virt` 커널을 빌더와 대상에 복사한다. 두 환경의 초기 파일시스템은 `mkinitfs`로 따로 만든다.
- 빌더는 두 가상 CD를 읽기 전용으로 마운트한다. VM의 DMI 제품명이 입력에 담긴 실행 ID와 일치하고 디스크 한 개가 모두 비어 있을 때만 파티션을 만든다. QEMU 검사는 512 MiB, CLI는 8 GiB를 사용한다. 첫 파티션은 EXTLINUX와 커널, 대상 초기 파일시스템을 담고 두 번째 파티션은 Ubuntu 파일을 담는다.
- 빌더는 `bsdtar --chroot --numeric-owner -xpf`로 새 ext4 파일시스템에만 전개한다. 경로 이탈과 경고를 실패로 처리한다. 변환 중에는 입력 안의 프로그램을 실행하지 않는다.

## SSH와 재부팅

Go 테스트는 컨테이너 안에서 임시 Ed25519 키 쌍을 만든다. 입력 ISO에는 공개키 한 개와 Ubuntu Base만 담는다. 빌더 VM에는 네트워크 카드를 연결하지 않는다.

대상 디스크에서 부팅하면 `switch_root`로 Ubuntu에 진입한다. BusyBox init으로 DHCP를 설정하고 첫 부팅에서만 SSH 호스트 키와 머신 ID를 만든다. Dropbear는 선택한 개발 그룹에 공개키 인증만 허용하며 root 접속을 차단한다. 개발 계정은 추가 인증 없이 `sudo`로 관리자 권한을 얻는다. 실험용 포트는 격리된 컨테이너의 `127.0.0.1:2222`에서만 열린다.

| 검사 | 통과 조건 |
| --- | --- |
| 첫 접속 | 할당된 터미널에서 Ubuntu 셸 실행, 원본 파일의 권한과 링크 확인, `sudo -n id -u` 결과 0, `apt-get check` 성공 |
| 인증 거부 | 미등록 키와 비밀번호 방식으로는 접속할 수 없고 서버가 공개키 방식만 제시 |
| 두 번째 부팅 | 첫 접속에서 기록한 호스트 키로 엄격히 검증하고, 머신 ID와 `~/work` 내용이 동일 |
| 잘못된 입력 | 파일 누락, 경로 이탈, 복수 공개키, 기존 계정에 각각 다른 실패 신호를 출력 |

검사에 모두 통과하면 `dist/m3/boot/`에 `builder.iso`와 아키텍처 및 SHA-256을 담은 `manifest.json`을 만든다. 입력 ISO, 가상 디스크와 테스트 키는 정리한다. 패키지 버전과 생성 시각에 따라 새 빌드의 해시가 달라질 수 있다.

## 한계

QEMU 검사는 `alice@demo-vm`으로 사용자 지정이 적용되는지 확인한다. 계정 번호는 1000부터 비어 있는 UID·GID를 찾는다. Ubuntu Base에는 `sudo`가 없어 Alpine 패키지의 실행 파일, 플러그인과 musl을 복사한다. 기존 파일이 겹치면 중단한다. Ubuntu의 패키지 관리자는 이렇게 복사한 도구의 보안 업데이트를 관리하지 않는다. 다른 배포판과 이미 `sudo`가 있는 입력은 검증하지 않았다.

VirtualBox의 VISO 입력과 OVA 가져오기는 [이슈 06](../../.scratch/builder-iso/issues/06-windows-roundtrip.md)에서 확인한다.

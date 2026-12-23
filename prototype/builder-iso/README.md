# M2 개발용 VM 부팅 실험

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
- 빌더는 두 가상 CD를 읽기 전용으로 마운트한다. 실험용 DMI 표시가 있고 첫 디스크가 512 MiB의 빈 디스크일 때만 파티션을 만든다. 첫 파티션은 EXTLINUX와 커널, 대상 초기 파일시스템을 담고 두 번째 파티션은 Ubuntu 파일을 담는다.
- 빌더는 `bsdtar --chroot --numeric-owner -xpf`로 새 ext4 파일시스템에만 전개한다. 경로 이탈과 경고를 실패로 처리한다. 변환 중에는 입력 안의 프로그램을 실행하지 않는다.

검사에 모두 통과하면 `dist/m2/builder.iso`를 만들거나 교체하고 SHA-256을 출력한다. 입력 ISO와 가상 디스크는 테스트가 끝나면 정리한다. 패키지 버전과 생성 시각에 따라 새 빌드의 해시가 달라질 수 있다.

VirtualBox의 VISO 입력과 OVA 가져오기는 [이슈 06](../../.scratch/builder-iso/issues/06-windows-roundtrip.md)에서 확인한다.

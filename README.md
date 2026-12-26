# boxdwel

Linux rootfs와 SSH 공개키로 VirtualBox용 OVA를 만드는 Go CLI다. 완성된 OVA를 가져와 부팅하면 게스트 콘솔에서 설정할 필요 없이 SSH로 접속할 수 있다.

**현재는 개발 중인 프로토타입이다.** 아직 실행 파일과 빌더 ISO를 배포하지 않는다. 직접 사용하려면 [소스에서 빌드](#개발)한 실행 파일과 `boot` 폴더가 필요하다. [첫 알파](.scratch/alpha/spec.md)에서는 첫 변환 시 Alpine 공식 파일을 자동으로 내려받고 이후에는 오프라인으로 재사용할 계획이다.

## 변환

Windows x64에서 VirtualBox 7.2와 OpenSSH 클라이언트를 사용한다. `boxdwel.exe`, 동봉된 `boot` 폴더와 Ubuntu Base가 있는 디렉터리에서 PowerShell을 연다.

신뢰할 수 있는 원본을 준비하고 [Ubuntu의 SHA-256 목록](https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/SHA256SUMS) 또는 [Alpine의 SHA-256](https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/alpine-minirootfs-3.25.1-x86_64.tar.gz.sha256)과 대조한다. OpenSSH 형식의 Ed25519 공개키 한 개를 사용하고 개인키는 호스트에 둔다.

```powershell
.\boxdwel.exe convert --rootfs .\ubuntu-base-24.04.5-base-amd64.tar.gz --public-key "$HOME\.ssh\id_ed25519.pub" --output "$HOME\dev.ova"
```

사용자 홈 폴더의 `dev.ova`를 VirtualBox에 가져와 시작한 뒤 `ssh -p 2222 developer@127.0.0.1`로 접속한다. 개발 계정은 비밀번호 없이 `sudo`를 사용할 수 있으므로 등록한 키를 관리자 자격 증명으로 취급한다.

| 옵션 | 기본 동작 |
| --- | --- |
| `--user` | `developer`. 같은 계정이나 그룹이 있으면 중단한다. |
| `--hostname` | 입력 파일명에서 확장자를 빼고 영문 소문자, 숫자, 하이픈으로 정리한다. |
| `--ssh-port` | 호스트 `127.0.0.1:2222`를 게스트의 22번 포트로 전달한다. |
| `--refresh` | 캐시가 있어도 온라인 목록을 확인한다. 갱신에 실패하면 이전 캐시를 유지하고 변환을 중단한다. |
| `--boot-source` | 직접 신뢰하는 HTTPS 공급원 디렉터리를 지정한다. 별도 캐시를 사용한다. |

## 빌더 ISO와 오프라인 변환

실행 파일 옆의 `boot` 폴더에 `manifest.json`과 `builder.iso`를 둔다. 최초 실행에서 아키텍처와 SHA-256을 확인한 뒤 사용자 캐시에 저장한다. 이후에는 파일의 SHA-256을 다시 대조하고 네트워크 없이 사용한다. `BOXDWEL_CACHE_DIR` 환경 변수로 캐시 위치를 바꿀 수 있다.

동봉본과 캐시가 둘 다 없거나 `--refresh`를 사용하면 기본적으로 GitHub의 `mark4653/boxdwel` 최신 릴리스에서 두 파일을 찾는다. **현재 공개 릴리스가 없으므로 동봉본을 사용한다.** 자체 공급원은 같은 디렉터리에 두 파일을 제공해야 한다. 목록은 `{"arch":"amd64","sha256":"<64자리 소문자 16진수>"}` 형식이다. 해시는 파일과 목록이 일치하는지 검사하므로 목록을 제공하는 출처를 신뢰할 수 있어야 한다.

`--refresh`로 받은 빌더는 새 OVA를 만들 때 사용한다. 기존 OVA, VM과 원본 rootfs는 그대로 유지된다. 새 VM으로 작업 파일과 설정이 자동 이전되지는 않는다.

## 처리 방식

1. 원본은 읽기 전용 입력으로 복사한다. 임시 빌더 VM에 네트워크를 연결하지 않고 빌더 ISO, [VISO](https://docs.oracle.com/en/virtualization/virtualbox/7.2/user/AdvancedTopics.html), 동적 할당 8 GiB VDI를 연결한다.
2. 빌더는 실행 ID와 빈 디스크를 확인하고 rootfs를 전개한다. 공통 커널, 최소 초기화 환경, 개발 계정, SSH와 sudo를 준비한 뒤 종료한다.
3. 호스트는 명시적 성공 신호와 정상 종료를 확인하고 변환용 매체를 분리한다. 메모리 2 GiB와 NAT를 설정한 뒤 OVA를 내보낸다.
4. 설정과 디스크의 SHA-256을 OVA 내부 목록과 비교한다. 출력 파일은 덮어쓰지 않는다. 같은 볼륨에서 하드 링크를 지원하는 위치(예: NTFS)를 사용한다.

`Ctrl+C`로 취소하면 이번 실행의 임시 VM과 작업 파일을 정리한다. VM이나 매체 등록 해제에 실패하면 파일을 보존하고 해당 경로를 오류에 표시한다. VM의 가져오기와 이후 관리는 VirtualBox에서 한다.

## 개발

Linux x86_64, Go 1.22 이상과 루트리스 Podman으로 [빌더 ISO](prototype/builder-iso/README.md)를 먼저 만든다. 저장소 루트에서 다음 명령으로 CLI를 검사하고 빌드한다.

```sh
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/m4/boxdwel.exe ./cmd/boxdwel
```

Windows 검증용 묶음은 [일괄 검사 안내](prototype/windows-check/README.md)에 따라 준비한다. 이 검사는 사용자 개인키를 사용하지 않는다.

## 검증 범위와 제약

| [마일스톤](.scratch/builder-iso/spec.md) | 실행 환경 | 검증한 입력과 동작 |
| --- | --- | --- |
| [M3 첫 OVA](.scratch/builder-iso/issues/06-windows-roundtrip.md#answer) | Windows x64, VirtualBox 7.2.22 | Ubuntu Base 24.04.5 amd64 변환, 동일 OVA 두 번 가져오기, SSH와 sudo, VM별 호스트 키와 머신 ID |
| [M4 공통 빌더](.scratch/builder-iso/issues/07-portability-recovery.md#answer) | Linux x86_64, QEMU | Ubuntu Base 24.04.5와 Alpine 미니 rootfs 3.25.1 부팅, SSH와 sudo, 재부팅 후 작업 보존 |

Windows에서 실부팅을 확인한 빌더는 M3다. M4에서 추가한 Alpine 호환성은 로컬에서 확인했다.

최소 터미널 환경에서 BusyBox init을 사용한다. systemd 서비스는 지원하지 않는다. 기존 sudo 파일과 충돌하면 변환을 중단한다. 빌더에서 복사한 SSH 서버와 sudo는 게스트 패키지 관리자로 갱신되지 않는다.

## 라이선스

boxdwel 자체 코드는 [MIT 라이선스](LICENSE)로 제공한다. Alpine 부팅 이미지와 패키지, 사용자가 준비하는 rootfs 등 외부 구성 요소에는 각각의 라이선스가 적용된다.

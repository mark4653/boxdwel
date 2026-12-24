# boxdwel

Linux rootfs를 VirtualBox에서 가져올 수 있는 OVA로 변환하는 Go CLI다. 첫 목표는 Windows에서 Ubuntu Base를 가져와 게스트 콘솔을 조작하지 않고 SSH로 접속하는 것이다. [설계와 검증 범위](.scratch/builder-iso/spec.md)는 마일스톤별로 기록한다.

## 변환

VirtualBox 7.2와 OpenSSH 클라이언트가 있는 Windows x64에서 사용한다. 현재 입력 범위는 **신뢰할 수 있는 Ubuntu Base 24.04.5 amd64**와 OpenSSH 형식의 Ed25519 공개키 한 개다. [Ubuntu의 SHA-256 목록](https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/SHA256SUMS)과 원본을 대조한다. 개인키는 호스트에 둔다.

```powershell
.\boxdwel.exe convert --rootfs .\ubuntu-base-24.04.5-base-amd64.tar.gz --public-key "$HOME\.ssh\id_ed25519.pub" --output .\dev.ova
```

완성된 OVA를 VirtualBox에 가져와 시작한 뒤 `ssh -p 2222 developer@127.0.0.1`로 접속한다. 개발 계정은 비밀번호 없이 `sudo`를 사용할 수 있으므로 등록한 키를 관리자 자격 증명으로 취급한다.

| 옵션 | 기본 동작 |
| --- | --- |
| `--user` | `developer`. 같은 계정이나 그룹이 있으면 중단한다. |
| `--hostname` | 입력 파일명에서 확장자를 빼고 영문 소문자, 숫자, 하이픈으로 정리한다. |
| `--ssh-port` | 호스트 `127.0.0.1:2222`를 게스트의 22번 포트로 전달한다. |

## 처리 방식

1. 원본은 읽기 전용 입력으로 복사한다. 임시 빌더 VM에 네트워크를 연결하지 않고 빌더 ISO, [VISO](https://docs.oracle.com/en/virtualization/virtualbox/7.2/user/AdvancedTopics.html), 동적 할당 8 GiB VDI를 연결한다.
2. 빌더는 실행 ID와 빈 디스크를 확인하고 rootfs를 전개한다. 공통 커널, 최소 초기화 환경, 개발 계정, SSH와 sudo를 준비한 뒤 종료한다.
3. 호스트는 명시적 성공 신호와 정상 종료를 확인하고 변환용 매체를 분리한다. 메모리 2 GiB와 NAT를 설정한 뒤 OVA를 내보낸다.
4. 설정과 디스크의 SHA-256을 OVA 내부 목록과 비교한다. 출력 파일은 덮어쓰지 않는다. 같은 볼륨에서 하드 링크를 지원하는 위치(예: NTFS)를 사용한다.

`Ctrl+C`로 취소하면 이번 실행의 임시 VM과 작업 파일을 정리한다. VM 등록 해제에 실패하면 파일을 보존하고 해당 경로를 오류에 표시한다. VM의 가져오기와 이후 관리는 VirtualBox에서 한다.

## 개발

Linux x86_64, Go 1.22 이상과 루트리스 Podman으로 [빌더 ISO](prototype/builder-iso/README.md)를 먼저 만든다. 저장소 루트에서 다음 명령으로 CLI를 검사하고 빌드한다.

```sh
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/m3/boxdwel.exe ./cmd/boxdwel
```

Windows에서 실제 부팅과 두 번의 가져오기는 [이슈 06](.scratch/builder-iso/issues/06-windows-roundtrip.md)에서 별도로 검증한다. 현재 복사해 넣은 SSH 서버와 sudo는 Ubuntu 패키지 관리자로 갱신되지 않는다.

# 기술 구조와 대안

첫 버전의 구성과 후보 기술을 구분해 정리했다. 사용자에게 보이는 동작과 실패 처리의 기준은 [설계 문서](design.md)다. 아래 후보들은 아직 Windows 호스트에서 검증하지 않았다.

## 구성 요소와 제어 흐름

```mermaid
flowchart TB
    CLI[Windows CLI] --> W[Windows 실행 관리자]
    F[탐색기와 편집기의 파일 접근] --> W
    W --> V[VirtualBox 제어]
    V --> VM[관리 VM]
    VM --> M[VM 내부 관리자]
    M --> A[Ubuntu 환경 A]
    M --> B[Ubuntu 환경 B]
```

Windows 계정마다 관리 VM 하나를 두고, 그 안에서 여러 환경이 커널을 공유한다. Windows CLI와 실행 관리자는 같은 Go 실행 파일(`boxdwel.exe`)을 각각 별도 프로세스로 실행한다. VM 내부 관리자는 관리 ISO에 포함하는 Linux용 Go 프로그램이다.

| 구성 요소 | 책임 |
| --- | --- |
| Windows CLI | 사용자 입력, 작업 요청, 진행 상황과 오류 표시. 관리 정책을 각 화면에 중복 구현하지 않는다. |
| Windows 실행 관리자 | 환경 목록·이름·디스크 위치·사용자 설정을 관리하고 VirtualBox의 VM 및 가상 디스크 연결을 제어한다. 파일 접근 자동 시작과 호스트 포트 연결 요청을 조정한다. |
| VM 내부 관리자 | 연결된 디스크의 Linux 파일시스템을 마운트하고 환경을 시작·종료한다. 환경 내부 사용자 초기화, 네트워크 및 실제 실행 상태를 관리한다. |
| 개별 리눅스 환경 | 사용자 셸, 패키지, systemd 서비스와 Docker 등의 개발 작업을 실행한다. 공용 VM이나 다른 환경을 관리하는 역할은 맡지 않는다. |

환경 등록 정보는 Windows가 관리한다. VM의 전원 상태는 VirtualBox에서, 실행 중인 환경과 마운트 상태는 VM 내부 관리자에게서 확인한다. VM이 실행 중이어도 내부 관리자와 통신할 수 없다면 환경 상태는 미확인으로 표시한다.

## 관리 요청과 데이터 전송

같은 Windows 계정의 여러 CLI 탭은 계정별 실행 관리자가 제공하는 로컬 전용 이름 있는 파이프(named pipe) 하나로 관리 요청과 응답을 주고받는다. 파이프 접근 권한은 해당 계정으로 제한하고 원격 접속은 거부한다. 터미널의 셸 입출력은 별도 연결을 사용한다. Windows 실행 관리자와 VM 내부 관리자는 관리 VM이 실행되는 동안 키 인증 SSH 연결 하나를 유지한다. 같은 연결로 여러 탭에서 들어온 관리 요청의 응답과 게스트 쪽 포트 변경 알림을 주고받으며, 마지막 탭이 닫혀도 연결을 유지한다. 이 연결이 끊기면 기존 셸과 적용된 포트 규칙을 유지하고, 재연결 후 실제 상태와 대조한다. 사용자 입력을 임의의 셸 명령 문자열로 조립하지 않는다. [Microsoft named pipe 접근 제어](https://learn.microsoft.com/en-us/windows/win32/ipc/named-pipe-security-and-access-rights), [OpenSSH 설정](https://man.openbsd.org/sshd_config)

Windows 실행 관리자가 중단돼도 VM을 종료하지 않는다. 다시 시작하면 등록된 VM의 UUID로 전원과 연결 디스크를 조회하고, VM 내부 관리자에게 환경·세션·포트 상태를 확인한다. 성공 여부가 불명확한 작업은 먼저 실제 결과를 확인한다.

## 권한과 저장 위치

Windows 실행 관리자는 일반 사용자 권한으로 동작한다. 공통 ISO 설치나 SMB 초기 설정처럼 권한 상승이 필요한 작업만 분리한다. 권한을 높인 프로세스에서도 입력, 대상 경로와 설치 파일을 다시 확인한다. 승인이 거부되면 기존 설치와 실행 중인 VM을 유지한다.

| 범위 | 저장 대상 | 선택 이유 |
| --- | --- | --- |
| 설치된 버전별 공용 ISO | 커널·모듈·관리 프로그램과 기본 도구 | 계정마다 부팅 이미지를 복제하지 않고 같은 버전을 읽기 전용으로 공유한다. |
| Windows 계정 | 등록 정보, 설정, 클라이언트 키와 서버 공개키, 복구 기록 | 게스트가 부팅되지 않아도 목록 조회와 복구가 가능하다. |
| 계정별 관리 상태 VDI | 게스트의 영속 상태와 서버 키 | 게스트 신원을 공용 ISO에 넣지 않고 이미지 교체 후에도 보존한다. |
| 환경별 VDI | rootfs, 설치 패키지와 사용자 파일 | 필요한 환경의 디스크만 연결하고 독립적으로 종료한다. |
| 실행 중인 VM의 메모리 | 임시 파일, 소켓, 세션 출력 버퍼 | 일시적인 실행 상태가 다음 부팅에 남지 않는다. |

## 후보와 선택 근거

| 영역 | 먼저 검증할 후보 | 대안과 전환 조건 |
| --- | --- | --- |
| 환경 실행 | systemd-nspawn + machined로 개별 rootfs와 init를 관리 | Docker·rootless 컨테이너·UID 보존 요구를 충족하기 어렵다면 같은 시험으로 LXC를 비교한다. 직접 namespace 관리 코드는 구체적인 필요가 확인된 뒤 검토한다. |
| VM 제어 | Windows 실행 관리자는 첫 버전에서 VM 시작·상태 조회, 환경 VDI 연결·분리, VirtualBox NAT 규칙 변경에 `VBoxManage`를 우선 사용한다. | 특정 작업에서 상태나 오류를 신뢰성 있게 판별하기 어려운 경우 그 작업에 한해 Go에서 VirtualBox API를 직접 호출하는 방식을 비교한다. |
| 터미널 | SSH 초기 인증 후 Eternal Terminal로 환경 내 대화형 셸에 접속 | 네이티브 Windows 배포, 출력 복구, 창 종료·절전 구분, 사용자 멀티플렉서 호환성 등을 검토한다. 통합·보완 비용이 과도하거나 요구 충족이 어렵다면 전용 PTY 중계를 비교한다. 사용자용 양방향 개별 명령 실행 기능은 범위에 추가하지 않는다. |
| Windows에서 Linux 파일 접근 | Windows SMB 대체 포트 매핑과 실행 관리자의 자동 시작 처리 | 꺼진 VM의 자동 시작, 일반 파일 경로, 저장 동작을 안정적으로 충족하지 못하면 WinFsp 기반 접점을 비교한다. 추가 드라이버 도입은 별도 결정이 필요하다. |
| Linux에서 Windows 파일 접근 | 관리 VM이 드라이브별로 `vboxsf`를 한 번 마운트하고 각 환경에 바인드 마운트 | 기본 사용자의 UID·GID가 서로 다른 두 환경에서 같은 Windows 프로젝트 파일을 읽고 수정할 수 있는지, 양쪽의 변경 내용과 링크가 어떻게 보이는지 확인한다. |
| 디스크 연결 | VirtualBox SATA 핫플러그 | 다른 환경의 작업을 유지하면서 새 VDI를 연결하고, 마운트 해제 후 분리할 수 있는지 확인한다. |
| 내부 DNS | 관리 VM의 dnsmasq | 실행 중인 이름 등록·회수와 일반 도메인 조회를 함께 확인한다. |
| 포트 전달 | VirtualBox NAT와 관리 VM의 환경별 중계 | TCP는 systemd-socket-proxyd를 먼저 검토한다. UDP는 복수 클라이언트에 대한 응답 전달을 확인한 뒤 도구를 정한다. |

### 환경 실행과 파일 소유권

systemd-nspawn이나 LXC로 셸을 실행했다고 Docker·Distrobox까지 동작한다고 판단하지 않는다. 관리 VM → 개별 환경 → 내부 컨테이너 사이의 cgroup 위임, UID/GID 범위, 저장 드라이버와 마운트 권한이 맞아야 한다. 초기 호환성 판단에는 Docker 자체 사용과 rootless Podman을 이용한 일반 사용자의 Distrobox 생성·진입을 모두 포함한다. 두 사용 사례의 실제 동작은 아직 검증하지 않았다.

가져온 파일의 소유권 보존과 환경 기본 사용자 권한의 Windows 파일 공유가 일관된 UID 모델로 동작해야 한다. 런타임의 기본 종료 제한이 자동 강제 종료를 유발하지 않는지도 확인한다.

### 탐색기에서 중지된 환경 열기

예를 들어 `\\boxdwel-ubuntu\root`를 열면 Windows 실행 관리자가 환경에 배정된 로컬 포트에서 요청을 받고 관리 VM과 해당 환경을 시작한다. Samba는 파일 공유와 인증을 맡는다. 환경마다 서버 이름을 구분해 같은 `root` 공유 이름을 쓴다.

새 SMB 연결에서 공유 이름은 인증 후의 `TREE_CONNECT` 요청에 들어간다. 첫 TCP 연결만으로 어느 공유를 열려는지 알 수 없으므로 공통 수신 포트 하나로 여러 환경 중 하나를 선택할 수 있다고 가정하지 않는다. [Microsoft SMB 연결 예시](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-smb2/c9efe8ca-ff34-44d0-bfbe-58a9b9db50d4)

두 환경을 동시에 열 때는 Windows가 어느 환경을 깨울지와 Samba가 어느 디스크를 공유할지를 각각 확인한다. 두 경로 모두 공유 이름이 `root`이므로 Windows에서 구분한 포트만으로 Samba의 공유 대상까지 결정되지는 않는다. 관리 VM의 Samba 서비스 하나에서 연결 대상과 등록된 환경 디스크를 대응시키는 구성을 먼저 검증한다. Samba가 인식한 서버 이름이나 수신 IP로 연결을 구분할 수 있는지 확인하고, 같은 상대 경로에 서로 다른 내용의 파일을 둔 뒤 한쪽에서 저장한 결과를 두 디스크에서 대조한다. [Samba 설정의 변수 치환](https://www.samba.org/samba/docs/current/man-html/smb.conf.5.html#VARIABLESUBSTITUTIONS)

Windows에서 [대체 포트 매핑](https://learn.microsoft.com/en-us/windows-server/storage/file-server/smb-ports)에 필요한 권한, 즐겨찾기에서 연 경로가 매핑을 사용하는지, 부팅에 걸리는 시간 동안 최초 요청이 유지되는지를 확인한다. SMB의 실패가 셸 진입을 막아서는 안 된다.

## 주요 결정 기록

- [환경별 내부 포트 분리](adr/0001-independent-environment-ports.md)
- [환경별 데이터 디스크 분리](adr/0003-per-environment-data-disks.md)
- [관리 ISO 빌드 저장소 분리](adr/0004-management-image-repository.md). 이 결정이 [초기의 자체 커널 빌드 구상](adr/0002-separate-kernel-build-repository.md)을 대체했다.

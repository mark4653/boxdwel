# Windows에서 OVA 변환과 첫 SSH 접속 일괄 검증

Status: claimed
Type: task
Blocked by: 03, 04, 05

Windows VirtualBox에서 빌더의 결과를 판정하고 같은 OVA를 두 번 가져와 각각 접속할 수 있는가?

## 판정 기준

- [공유 폴더](../../../docs/agents/development.md)를 이용해 사용자 명령 한 번으로 실행한다. 빌드와 실행을 구분할 수 있도록 결과, 단계별 오류와 로그를 남긴다. 개인키는 호스트에만 둔다.
- 정상 VISO 입력과 파일 누락을 구분한다. 정상 흐름에서 실제 Ubuntu Base로 OVA를 만들고 빌더 매체나 원본 없이 가져와 부팅한다.
- 첫 VM은 기본 루프백 포워딩을 그대로 확인한다. 두 번째 VM은 충돌을 피하도록 호스트 포트를 조정한다. SSH 접속과 관리 명령 실행, 두 VM의 서로 다른 호스트 키와 머신 ID를 확인한다.
- 실패한 단계와 그로 인해 실행하지 못한 단계를 구분한다. 이번 실행의 임시 자원만 정리하고 기존 VM은 보존한다.

## Comments

- 빌드 시점에 CLI와 빌더의 SHA-256 및 커밋을 고정한다. 호스트 도구는 자신의 폴더에 실행별 보고서를 만들고 실제 입력과 빌드가 일치하는지 확인한다. 개인키와 VM은 호스트의 전용 작업 폴더에만 둔다.
- 첫 VM은 가져온 NAT 규칙을 바꾸지 않고 확인한다. 두 번째 VM에만 다른 포트를 설정한다. 한 단계가 실패하면 그 뒤 단계는 미실행으로 남기고, 등록 경로와 ID가 이번 실행에 해당하는 VM만 정리한다.
- 2026-12-24 Linux amd64에서 [일괄 도구](../../../prototype/windows-check/README.md)를 실행했다. `results-2365522923`에서 9단계 모두 통과했다. 원격 배포는 사용하지 않았다. Oracle VBoxManage 7.2.20r175154의 실제 명령과 VDI, VISO, OVA를 사용했다. 가상화가 필요한 시작·종료와 실행 상태는 로컬 시험용 어댑터와 QEMU TCG로 대체했다.
- 입력 누락 9.4초, 변환 120초, 두 번의 가져오기·접속·종료 약 42초, 식별자 분리와 정리까지 확인했다. `go test ./...`, Windows amd64 교차 빌드와 `go vet`가 통과했다. 이 결과는 Windows VirtualBox의 실부팅 증거로 사용하지 않는다.
- 2026-12-24에 M3 빌더와 Ubuntu Base를 `VMShared/boxdwel-m3-992796e`로 전달했다. [07 복구 검증](07-portability-recovery.md#answer)에서 찾은 임시 매체 정리 문제를 수정한 뒤, 실행 기록이 없고 해시가 일치하는 것을 확인하고 같은 위치의 두 실행 파일을 `5b5c935`로 갱신했다. 폴더명은 최초 전달 버전으로 유지했다. 검사 보고서의 `Revision`으로 실제 실행 버전을 확인한다.
- 전달본의 SHA-256은 `boxdwel.exe`가 `73e5b8dea80fceb959b55c6b40db01e88e4636a3c3312575b2d1659712a358f3`, `boxdwel-check.exe`가 `ac04924657e59ac286a566c3194d4fa59a91b05c73af216a664847d7bf5d7669`이다. [05의 M3 빌더](05-boot-cache.md)와 Ubuntu 원본은 그대로다.
- 다음 단계는 Windows 호스트의 공유 폴더에서 PowerShell로 `.\boxdwel-m3-992796e\boxdwel-check.exe`를 한 번 실행하고 같은 디렉터리의 `results-*/summary.json`과 로그를 회수하는 것이다. 그 전에는 이슈를 완료 처리하지 않는다.

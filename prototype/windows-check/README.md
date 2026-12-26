# Windows VirtualBox 일괄 검사

[이슈 06](../../.scratch/builder-iso/issues/06-windows-roundtrip.md)의 개발용 도구다. 사용자 VM의 수명 주기 관리는 boxdwel CLI의 기능에 포함하지 않는다.

## 준비

1. Linux에서 [Ubuntu Base와 빌더 ISO](../builder-iso/README.md)를 준비한다. 저장소 루트에서 `./prototype/windows-check/package.sh`를 실행한다.
2. 공유 폴더에 새 디렉터리를 만들고 `dist/m4/`에서 `boxdwel.exe`, `boxdwel-check.exe`, `ubuntu-base-24.04.5-base-amd64.tar.gz`, `boot/builder.iso`, `boot/manifest.json`만 같은 구조로 복사한다. 실행 파일은 Windows x64용이다.
3. Windows에서 VirtualBox 7.2와 OpenSSH 클라이언트를 사용할 수 있어야 한다. 2222번 포트가 사용 중이면 기존 프로세스를 건드리지 않고 중단한다.

## 한 번의 호스트 실행

전달한 디렉터리에서 PowerShell을 열고 한 번 실행한다.

```powershell
.\boxdwel-check.exe
```

검사 도구는 실행 파일과 같은 위치에 매번 새 `results-*` 폴더를 만든다. `summary.json`의 실행 ID, 커밋, 호스트 환경, VirtualBox 버전과 단계별 결과를 확인한다. `run.log`에 소요 시간과 오류를 기록한다. `missing.log`와 `convert.log`는 빌더 결과, `guest1.log`와 `guest2.log`는 각 VM의 시리얼 출력이다. 실패 뒤에 실행하지 않은 단계는 `not-run`으로 남는다.

콘솔의 `cleanup`은 정리 단계가 시작됐다는 뜻이다. 앞 단계에서 실패해도 정리는 실행한다. SSH에 성공한 VM의 시리얼 로그가 없거나 비어 있으면 정리 단계가 실패한다. `summary.json`의 `Done`이 `true`이고 `Steps`의 9개 값이 모두 `pass`이면 통과다. 검사에서 만든 OVA는 정리할 때 삭제하므로 개인용 OVA는 [변환 명령](../../README.md#변환)으로 만든다.

- 입력용 VISO에서 임시 공개키 복사본을 제외해 파일 누락을 확인한다. 정상 변환은 같은 캐시와 실제 CLI로 진행한다.
- OVA를 가져와 기본 루프백 포워딩을 확인한다. 두 번째로 가져온 VM에는 사용 가능한 다른 포트를 설정한다. SSH 공개키 접속과 `sudo`, 패키지 상태를 확인하고 두 머신 ID와 SSH 호스트 키가 각각 다른지 비교한다.
- 임시 개인키, 캐시, OVA와 가져온 VM은 호스트의 사용자 캐시 아래 새 작업 폴더에 둔다. 검사가 끝나면 이번 실행에서 만든 자원만 정리한다. 임시 VM을 해제하지 못하면 개인키를 지우고 콘솔에 보존 경로를 표시한다.

공유 폴더에 둔 파일은 자동 실행되지 않는다. 빌드 성공, Linux에서의 시험, Windows에서의 실행 결과를 따로 기록한다.

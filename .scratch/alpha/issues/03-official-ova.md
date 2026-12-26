# 03 공식 Alpine 파일로 Ubuntu OVA 만들기

Status: ready-for-agent
Type: task
Blocked by: 02

미리 확보한 공식 파일로 [빌더 VM](../spec.md#빌더-준비)을 실행해 Ubuntu Base를 VirtualBox용 OVA로 내보낼 수 있는가?

## 판정 기준

- [ ] 검증된 로컬 호환 목록과 일치하는 공식 ISO 원본, APK, Ubuntu Base와 테스트 공개키로 Go CLI에서 변환한다. 사용자 호스트에 셸이나 별도 빌드 도구를 요구하지 않는다.
- [ ] 네트워크를 끈 빌더 VM에 원본 ISO와 읽기 전용 VISO를 연결한다. APK 서명, 실행 ID와 빈 디스크를 확인한 뒤 원본 rootfs를 전개한다. 개인키와 호스트의 다른 파일은 매체에 담지 않는다.
- [ ] 명시적인 성공 신호와 정상 종료를 모두 확인하고 두 매체를 분리한 뒤 OVA를 내보낸다. 로컬에서 가져온 디스크로 Ubuntu에 SSH 접속하고 관리자 명령을 실행한다.
- [ ] 누락된 파일, 서명 오류와 중단 시 새 OVA를 남기지 않는다. 기존 파일과 무관한 VM을 보존하고 이번 변환에서 만든 임시 자원만 정리한다.

## Comments

- [02 실험](02-offline-workspace.md#answer)의 `prototype/local-builder` 브랜치 `2aafea1`을 참고한다. 실험용 512 MiB 디스크와 임시 키는 제품 기본값으로 사용하지 않는다. Windows 실부팅은 [13](13-windows-workflow.md)에서 확인한다.

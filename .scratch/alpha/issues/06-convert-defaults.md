# 06 rootfs 하나로 변환하고 접속 준비하기

Status: ready-for-agent
Type: task

기본 공개키가 있는 사용자가 [단축 명령](../spec.md#변환-명령)으로 OVA를 만들고 필요한 설정만 바꿀 수 있는가?

## 판정 기준

- [ ] `boxdwel convert ubuntu.tar.gz`가 사용자 홈의 `.ssh/id_ed25519.pub`를 사용하고 현재 디렉터리에 `ubuntu.ova`를 만든다. 기본 계정은 `developer`, 호스트 이름은 `ubuntu`, 루프백 포트는 `2222`다.
- [ ] 입력 경로 뒤의 옵션과 명시적 공개키·출력 경로를 적용한다. 기존 명시적 입력 형식과 그 호출자를 함께 확인하고 입력이 중복되거나 모호하면 거부한다.
- [ ] 공개키가 없으면 검사한 경로, `--public-key`와 `ssh-keygen -t ed25519` 사용법을 안내한다. 키를 자동 생성하지 않고 개인키나 복수 키를 거부한다.
- [ ] 기존 출력 파일을 덮어쓰지 않는다. 잘못된 입력과 출력은 네트워크 요청이나 임시 VM 생성 전에 거부한다.

## Comments

- 선행 이슈가 없다. 현재 프로토타입의 명시적 옵션으로 실행하는 [Windows 검사](../../builder-iso/issues/06-windows-roundtrip.md#answer)를 깨뜨리지 않도록 한다.
- [통합 전 검토 제안](../../builder-iso/issues/08-merge-review.md#standards)으로 공개키 파일 경로와 검증한 키 내용을 별개로 다루는 방식을 검토한다.

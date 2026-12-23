# M1 빌더 ISO 실험

Alpine의 가상화용 커널과 `mkinitfs`로 만든 초기 파일시스템을 BIOS 모드로 부팅한다. 빌더가 가상 CD에서 파일을 읽고 시리얼 포트로 결과를 보낸 뒤 스스로 종료하는지 확인한다. 이 단계에서는 하드 디스크를 연결하지 않는다.

## 실행

Linux x86_64에서 Go 1.22 이상과 루트리스 Podman을 사용한다. 저장소 루트에서 다음 명령을 실행한다.

```sh
./prototype/builder-iso/run.sh
```

최초 빌드에는 Alpine 이미지와 패키지를 받을 인터넷 연결이 필요하다. 실행 시에는 컨테이너의 네트워크를 끄고, QEMU에 네트워크 카드를 연결하지 않는다. QEMU와 ISO 제작 도구는 컨테이너 안에만 설치한다.

## 판정

Go 테스트가 읽기 전용 입력 ISO를 만들고 각 경우에 같은 빌더 ISO를 QEMU TCG로 부팅한다. 부팅당 제한 시간은 60초다.

| 입력 ISO | 기대하는 시리얼 출력 |
| --- | --- |
| `/boxdwel/message`의 내용이 한 줄의 `hello boxdwel`과 줄바꿈 | `BOXDWEL OK` |
| `/boxdwel` 디렉터리만 존재 | `BOXDWEL MISSING_INPUT` |

두 경우 모두 예상한 결과 한 줄과 정상 종료가 필요하다. QEMU 실행 오류, 시간 초과, 잘린 신호, 중복 신호는 실패다. 판정 로직만 확인할 때는 `go test ./prototype/builder-iso`를 사용한다.

전체 검사를 통과하면 `dist/builder.iso`를 만들거나 교체하고 SHA-256을 출력한다. 입력 ISO와 테스트 실행 파일은 임시 파일이다. Podman 빌드 캐시는 재사용한다. 베이스 이미지는 다이제스트로 고정했지만 패키지와 ISO 생성 시각에 따라 새 빌드의 해시는 달라질 수 있다.

VirtualBox의 VISO 입력과 OVA 가져오기는 [이슈 06](../../.scratch/builder-iso/issues/06-windows-roundtrip.md)에서 확인한다.

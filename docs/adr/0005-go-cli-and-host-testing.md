# 호스트 CLI는 Go로 작성하고 Windows 호스트에서 VirtualBox 동작을 검증한다

여러 운영체제에서 같은 CLI 코드를 사용하고 AlmaLinux 개발 환경에서 Windows용 실행 파일을 빌드하기 위해 Go를 선택한다.
현재 개발 환경은 중첩 가상화를 사용할 수 없는 VirtualBox 게스트이므로, 구현과 단위 테스트는 게스트에서 진행하고 실제 VM 부팅과 OVA 가져오기는 Windows 호스트의 VirtualBox에서 검증한다.

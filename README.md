# boxdwel

boxdwel은 리눅스 rootfs(`.tar.gz`)와 SSH 공개키로 VirtualBox용 OVA 파일을 만듭니다.
VirtualBox에 가져오면 첫 부팅부터 SSH로 접속할 수 있습니다.

## Windows용 빌드

지금은 직접 빌드해서 쓰는 프로토타입입니다.
Linux x86_64에서 [빌더 ISO를 준비한 뒤](prototype/builder-iso/README.md#실행) 저장소 루트에서 다음 명령을 실행하세요.

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/m4/boxdwel.exe ./cmd/boxdwel
```

Windows에서는 다음 세 가지를 같은 폴더에 두세요.

- `dist/m4/boxdwel.exe`
- `dist/m4/boot/`
- `downloads/ubuntu-base-24.04.5-base-amd64.tar.gz`

## 변환

Windows x64에 VirtualBox 7.2와 OpenSSH 클라이언트가 필요합니다.
파일을 복사한 폴더에서 PowerShell을 열고 Ubuntu Base를 변환하세요. 예시에서는 기본 경로의 Ed25519 공개키를 사용합니다.

```powershell
.\boxdwel.exe convert `
  --rootfs .\ubuntu-base-24.04.5-base-amd64.tar.gz `
  --public-key "$HOME\.ssh\id_ed25519.pub" `
  --output "$HOME\dev.ova"
```

## SSH 접속

홈 폴더에 생긴 `dev.ova`를 VirtualBox로 가져오세요. 가상 머신을 켠 뒤 PowerShell에서 접속합니다.

```powershell
ssh -p 2222 developer@127.0.0.1
```

`developer` 계정은 비밀번호 없이 `sudo`를 쓸 수 있습니다. 이 가상 머신은 `systemd` 서비스를 지원하지 않습니다.

[알려진 제약](prototype/builder-iso/README.md#한계) · [개발 계획](.scratch/alpha/spec.md) · [MIT 라이선스](LICENSE)

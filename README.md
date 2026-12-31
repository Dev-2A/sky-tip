# Sky Tip ⛅

바깥 날씨에 따라 Windows 마우스 커서가 바뀌는 작은 프로그램이에요.
비가 오면 커서 옆에 비가 내리고, 밤이 되면 달이 떠요.

![날씨 10종과 커서 13종](docs/cursors.png)
![날씨에 따라 바뀌는 커서](docs/sky-tip-intro.gif)

## 이런 걸 해요

- 날씨 10종: 맑음, 맑은 밤, 구름 조금, 구름 낀 밤, 흐림, 안개, 약한 비, 강한 비, 눈, 천둥번개
- 커서 13종을 한 번에 바꾸고, 모래시계의 모래 색도 날씨를 따라가요
- 30분마다 날씨를 확인하고, 인터넷이 안 되면 마지막 날씨를 유지해요

## 쓰는 방법

1. [Releases](https://github.com/Dev-2A/sky-tip/releases)에서 `sky-tip.exe`를 받아요
2. 계속 둘 폴더로 옮긴 뒤 실행해요. 설치는 필요 없어요
3. 시계 근처의 날씨 아이콘을 눌러 도시와 크기를 골라요

서명이 없는 exe라서 "Windows의 PC 보호" 창이 뜰 수 있어요.
직접 확인하고 싶다면 아래 방법으로 소스에서 빌드할 수 있어요.

| 메뉴 | 하는 일 |
| --- | --- |
| 날씨 미리보기 | 다른 날씨의 커서를 구경해요 |
| 도시 | 날씨를 확인할 도시를 골라요 (18곳) |
| 커서 크기 | 기본(32픽셀), 조금 크게(48픽셀) |
| 글자 입력 커서에 그림 빼기 | 글을 쓸 때 날씨 그림을 숨겨요 |
| 잠깐 끄기 | 원래 커서로 돌아가요 |
| PC 켤 때 자동 실행 | 로그인하면 저절로 켜져요 |

## 커서가 원래대로 안 돌아올 때

보통은 **종료**를 누르면 돌아와요. 프로그램이 강제로 꺼졌다면 exe가 있는 폴더에서 실행하세요.

```bat
sky-tip.exe --restore
```

그래도 안 되면 Windows에서 로그아웃한 뒤 다시 로그인하세요.
원래 커서 파일과 커서 설정은 바꾸지 않아요.

## 알아 두면 좋은 점

- 화면 배율 100%, 기본 포인터 크기에서 확인했어요. 배율이 높거나 포인터를 키운 PC에서는 크기가 다를 수 있어요
- 자기만의 커서를 쓰는 앱 안에서는 바뀌지 않아요
- 지우려면 자동 실행을 끄고 종료한 뒤, exe와 `%AppData%\sky-tip` 폴더를 지우세요

## 개인정보

고른 도시의 대략적인 좌표만 Open-Meteo로 보내요. 내 위치를 찾거나 다른 정보를 보내지 않아요.
인터넷 요청이라서 IP 주소는 Open-Meteo 서버에 보일 수 있어요.

## 개발

Windows와 Go 1.27이 필요해요.

```bat
go run .
go test ./...
go vet ./...
```

커서 그림을 고쳤다면 파일을 다시 만들어요.

```bat
go run ./cmd/gencursors
```

exe 빌드:

```bat
go build -trimpath -ldflags "-H=windowsgui -s -w" -o sky-tip.exe .
```

## 출처

- [Weather data by Open-Meteo.com](https://open-meteo.com/) ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)). 날씨 코드를 10종으로 묶어서 사용해요
- [fyne.io/systray](https://github.com/fyne-io/systray), [Go](https://go.dev/). 라이선스는 [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt)에 있어요

## 라이선스

- 코드: [MIT](LICENSE)
- 커서와 아이콘 그림: [CC BY-NC 4.0](LICENSE-ART.md). 상업적으로 이용할 수 없어요

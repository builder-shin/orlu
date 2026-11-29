# third_party

업스트림 모듈을 그대로 복사해 server 모듈의 패키지로 둔 것이다. 각 폴더의 LICENSE를 따른다. 테스트 파일과 쓰지 않는 패키지는 뺐다.

- `squirrel`: github.com/mattermost/squirrel v0.5.0
- `morph`: github.com/mattermost/morph v1.1.0 (cmd, sqlite 드라이버, 테스트 도우미 제외)
- `gosaml2`: github.com/mattermost/gosaml2 v0.10.0 (types/response.go의 깨진 struct tag 두 개는 동작이 같게 지움)
- `xml-roundtrip-validator`: github.com/mattermost/xml-roundtrip-validator v0.1.0
- `pdf`: github.com/mattermost/pdf v0.0.0-20260925085853-316d43e077e6
- `rsc`: github.com/mattermost/rsc v0.0.0-20160330161541-bbaefb05eaa0 (gf256, qr 패키지만)
- `msgpack`: github.com/mattermost/msgpack/v5 v5.0.0-20260813205620-e158e8d3647e (github.com/vmihailenco/msgpack/v5 포크, 자체 go.mod 유지, go.mod의 replace로 연결)

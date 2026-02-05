# Go Module v2 検証

Go moduleでv2以上をリリースする際、モジュールパスに`/v2`を付けないとエラーになることを検証します。

## 検証手順

### Step 1: v1.0.0 をリリース

```bash
# コミットしてプッシュ
git add .
git commit -m "Initial commit: v1.0.0"
git push

# v1.0.0タグを作成
git tag v1.0.0
git push origin v1.0.0
```

### Step 2: v1.0.0 が使えることを確認

```bash
# 別のディレクトリで確認
mkdir /tmp/test-v1 && cd /tmp/test-v1

go mod init example.com/test

cat > main.go << 'EOF'
package main

import (
    "fmt"
    "github.com/stutkhd-0709/go-module-check"
)

func main() {
    fmt.Println(greeter.Hello("World"))
}
EOF

go mod tidy
go run .
# 出力: Hello, World!
```

### Step 3: 【間違った方法】v2.0.0 をリリース

greeter.goを更新（**go.modは変更しない**）:

```go
package greeter

const Version = "v2.0.0"

func Hello(name string) string {
    return "Hello, " + name + "!"
}

// v2で追加
func HelloV2(name string) string {
    return "Greetings, " + name + "! (v2 feature)"
}
```

```bash
git add .
git commit -m "v2.0.0: Add HelloV2"
git push

# 【これが間違い】go.modを変更せずにv2タグを打つ
git tag v2.0.0
git push origin v2.0.0
```

### Step 4: エラーを確認

```bash
mkdir /tmp/test-v2-wrong && cd /tmp/test-v2-wrong

go mod init example.com/test-v2

cat > main.go << 'EOF'
package main

import (
    "fmt"
    "github.com/stutkhd-0709/go-module-check"
)

func main() {
    fmt.Println(greeter.HelloV2("World"))
}
EOF

# v2.0.0を取得しようとする
go get github.com/stutkhd-0709/go-module-check@v2.0.0
```

**期待されるエラー:**
```
invalid version: module contains a go.mod file, so module path must match
major version ("github.com/stutkhd-0709/go-module-check/v2")
```

### Step 5: 【正しい方法】v2をリリースし直す

go.modを更新:

```
module github.com/stutkhd-0709/go-module-check/v2

go 1.21
```

```bash
git add .
git commit -m "Fix: Add /v2 to module path"
git push

# タグを付け直す
git tag -d v2.0.0
git push --delete origin v2.0.0
git tag v2.0.0
git push origin v2.0.0
```

### Step 6: 正しい方法で動作確認

```bash
mkdir /tmp/test-v2-correct && cd /tmp/test-v2-correct

go mod init example.com/test-v2-correct

cat > main.go << 'EOF'
package main

import (
    "fmt"
    "github.com/stutkhd-0709/go-module-check/v2"  // /v2を追加！
)

func main() {
    fmt.Println(greeter.HelloV2("World"))
}
EOF

go mod tidy
go run .
# 出力: Greetings, World! (v2 feature)
```

## 結論

| 方法 | go.mod | タグ | 結果 |
|------|--------|------|------|
| 間違い | `github.com/stutkhd-0709/go-module-check` | v2.0.0 | エラー |
| 正しい | `github.com/stutkhd-0709/go-module-check/v2` | v2.0.0 | 成功 |

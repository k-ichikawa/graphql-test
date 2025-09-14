FROM golang:1.24.3

WORKDIR /app

# go.modとgo.sumをまずコピー
COPY go.mod go.sum ./

# 次に、依存関係をダウンロード
RUN go mod download

# プロジェクトの残りのファイルをコピー
# ここで main.go, schema.graphqls, gqlgen.yml, resolver.go などがコピーされる
COPY . .

# アプリケーションをビルド
# 上記でコピーされたソースコードを使ってビルドされる
RUN go build -o graphql-server .
RUN ls -l graphql-server

# ビルドしたバイナリを実行
CMD ["./graphql-server"]
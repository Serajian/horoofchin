# مرحله‌ی ساخت: همون کاری که make wasm می‌کنه
FROM golang:alpine AS build
ENV GOPROXY=https://goproxy.io,direct
WORKDIR /src
COPY . .
RUN GOOS=js GOARCH=wasm go build -o docs/main.wasm ./wasm/ \
 && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" docs/wasm_exec.js \
 && cp horoofchin/data/words.txt.gz docs/words.txt.gz

# مرحله‌ی سرو: پوشه‌ی docs با nginx
FROM nginx:alpine
COPY --from=build /src/docs /usr/share/nginx/html
EXPOSE 80

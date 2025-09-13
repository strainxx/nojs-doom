# NoJS Doom

![Preview](preview.gif)

This project uses [PureDOOM](https://github.com/Daivuk/PureDOOM) to render doom frames and stream it to browser using multipart/x-mixed-replace. There is no JavaScript or WASM but you still can controll character and get almost smooth gameplay

# Usage
```
Usage of nojs-doom:
  -stream
        Use multipart streaming instead of single frames
```
```nojs-doom -stream```

# Building
Install mingw-w64-x86_64-go using MSYS2
```pacman -S mingw-w64-x86_64-go```
and then
```go build -v .```

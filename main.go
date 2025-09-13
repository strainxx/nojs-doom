package main

/*
#cgo CFLAGS: -std=c99 -I./include -Wno-deprecated-declarations -Wdeprecated-non-prototype
#define DOOM_IMPLEMENTATION
#define DOOM_IMPLEMENT_MALLOC
#define DOOM_IMPLEMENT_EXIT
#define DOOM_IMPLEMENT_FILE_IO
#define DOOM_IMPLEMENT_PRINT
#define DOOM_IMPLEMENT_GETTIME
#include <stdlib.h>
#include "PureDOOM.h"

void setup_keybindings() {
	doom_set_default_int("key_up",          DOOM_KEY_W);
	doom_set_default_int("key_down",        DOOM_KEY_S);
	doom_set_default_int("key_strafeleft",  DOOM_KEY_A);
	doom_set_default_int("key_straferight", DOOM_KEY_D);
	doom_set_default_int("key_use",         DOOM_KEY_E);
	doom_set_default_int("mouse_move",      0);
}
doom_key_t convert_key(char key){
	switch(key){
		case 'w':
			return DOOM_KEY_W;
		case 'a':
			return DOOM_KEY_A;
		case 's':
			return DOOM_KEY_S;
		case 'd':
			return DOOM_KEY_D;
		case 'e':
			return DOOM_KEY_E;
		default:
			return DOOM_KEY_UNKNOWN;
	}
}
doom_key_t special_key(int keyId){
	switch(keyId){
		case 0:
			return DOOM_KEY_SPACE;
		case 1:
			return DOOM_KEY_ESCAPE;

		case 2:
			return DOOM_KEY_LEFT_ARROW;
		case 3:
			return DOOM_KEY_RIGHT_ARROW;
		case 4:
			return DOOM_KEY_UP_ARROW;
		case 5:
			return DOOM_KEY_DOWN_ARROW;
		case 6:
			return DOOM_KEY_ENTER;
		default:
			return DOOM_KEY_UNKNOWN;
	}
}
*/
import "C"
import (
	"bytes"
	"encoding/base64"
	"flag"
	"fmt"
	"html/template"
	"image"
	"image/png"
	"time"
	"unsafe"

	"github.com/gin-gonic/gin"
)

func SetupDoom(WIDTH, HEIGHT int) {
	// Creating args cuz we dont want crashes
	args := []string{"nojs-doom.exe"}
	argc := C.int(len(args))
	argv := make([]*C.char, len(args)+1)
	for i, s := range args {
		argv[i] = C.CString(s)
	}
	argv[len(args)] = nil

	defer func() {
		for _, s := range argv {
			if s != nil {
				C.free(unsafe.Pointer(s))
			}
		}
	}()

	C.doom_set_resolution(C.int(WIDTH), C.int(HEIGHT))

	// Defined by us in the C part so we dont have to mess with the cgo too much
	C.setup_keybindings()

	// Finally
	C.doom_init(argc, (**C.char)(unsafe.Pointer(&argv[0])), 0)
}

func DoomLoop() {
	for {
		C.doom_update()
	}
}

func main() {

	streamFrames := flag.Bool("stream", false, "Use multipart streaming instead of single frames")

	flag.Parse()

	WIDTH := 320
	HEIGHT := 200
	SetupDoom(WIDTH, HEIGHT)

	fmt.Println("Doom initialized")

	if *streamFrames {
		go DoomLoop()
	}

	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.GET("/", func(ctx *gin.Context) {
		key := ctx.DefaultQuery("btn", "")

		if key == "lmb" || key == "rmb" {
			var mKey C.doom_button_t
			if key == "lmb" {
				mKey = C.doom_button_t(C.int(0))
			} else if key == "rmb" {
				mKey = C.doom_button_t(C.int(1))
			}
			C.doom_button_down(mKey)
			go func() {
				time.Sleep(100 * time.Millisecond)
				C.doom_button_up(mKey)
			}()
		} else if key != "" {
			// Idiotic key handling
			var cKey C.doom_key_t
			if len(key) == 1 {
				cKey = C.convert_key(C.char(key[0]))
			} else {
				switch key {
				case "space":
					cKey = C.special_key(C.int(0))
				case "esc":
					cKey = C.special_key(C.int(1))

				case "larrow":
					cKey = C.special_key(C.int(2))
				case "rarrow":
					cKey = C.special_key(C.int(3))
				case "uarrow":
					cKey = C.special_key(C.int(4))
				case "darrow":
					cKey = C.special_key(C.int(5))

				case "enter":
					cKey = C.special_key(C.int(6))
				default:
					cKey = C.special_key(C.int(-1)) // DOOM_KEY_UNKNOWN
				}
			}
			C.doom_key_down(cKey)
			go func(cKey C.doom_key_t) {
				time.Sleep(500 * time.Millisecond)
				C.doom_key_up(cKey)
			}(cKey)
		}

		if !*streamFrames {
			// Single frame mode
			C.doom_update()
			frameBuffPtr := C.doom_get_framebuffer(C.int(4))
			pixels := WIDTH * HEIGHT * 4
			frame := (*[1 << 30]uint8)(unsafe.Pointer(frameBuffPtr))[:pixels:pixels]

			img := image.NewRGBA(image.Rect(0, 0, WIDTH, HEIGHT))

			copy(img.Pix, frame)

			buf := new(bytes.Buffer)
			if err := png.Encode(buf, img); err != nil {
				ctx.String(500, "Failed to encode image")
				return
			}
			base64Str := base64.StdEncoding.EncodeToString(buf.Bytes())
			base64Str = "data:image/png;base64," + base64Str
			fmt.Println("Frame rendered" + base64Str[:35] + "...")
			ctx.HTML(200, "index.tmpl", gin.H{
				"frame": template.HTML("<img src=\"" + base64Str + "\" alt=\"Doom Frame\">"),
			})
		} else {
			ctx.HTML(200, "index.tmpl", gin.H{
				"frame": template.HTML("<img src=\"/stream\" alt=\"Doom Frame\">"),
			})
		}
	})

	if *streamFrames {
		// ty https://github.com/yscoder/multipart-x-mixed-replace-example/blob/master/server.js
		r.GET("/stream", func(ctx *gin.Context) {
			ctx.Header("Content-Type", "multipart/x-mixed-replace; boundary=--test")
			for {
				if ctx.IsAborted() {
					return
				}
				frameBuffPtr := C.doom_get_framebuffer(C.int(4))
				pixels := WIDTH * HEIGHT * 4
				frame := (*[1 << 30]uint8)(unsafe.Pointer(frameBuffPtr))[:pixels:pixels]

				img := image.NewRGBA(image.Rect(0, 0, WIDTH, HEIGHT))

				copy(img.Pix, frame)
				buf := new(bytes.Buffer)
				if err := png.Encode(buf, img); err != nil {
					ctx.String(500, "Failed to encode image")
					return
				}
				ctx.Writer.Write([]byte("--test\nContent-Type: image/png\nContent-Length: " + fmt.Sprint(buf.Len()) + "\n\n"))
				ctx.Writer.Write(buf.Bytes())
				time.Sleep(1 * time.Second / 30) // 30 FPS
			}
		})
	}

	r.Run()
}

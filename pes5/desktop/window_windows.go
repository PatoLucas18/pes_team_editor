// Ventana (WebView2) y diálogos de Windows.
package main

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"

	webview "github.com/jchv/go-webview2"
)

var ownerHwnd uintptr

func runWindow(url string) {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		root = os.TempDir()
	}
	dataDir := filepath.Join(root, "PESTeamEditor_PES5", "WebView2")
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		showError(tr(!spanishUI(), "No pude preparar los datos de WebView2:", "Could not prepare the WebView2 data:") + "\r\n" + err.Error())
		return
	}
	view := webview.NewWithOptions(webview.WebViewOptions{
		DataPath: dataDir, AutoFocus: true,
		WindowOptions: webview.WindowOptions{Title: appTitle, Width: 1500, Height: 950, Center: true},
	})
	if view == nil {
		showError(tr(!spanishUI(), "No se pudo iniciar WebView2. Instala Microsoft Edge WebView2 Runtime y vuelve a abrir PES Team Editor.", "Could not start WebView2. Install the Microsoft Edge WebView2 Runtime and open PES Team Editor again."))
		return
	}
	defer view.Destroy()
	ownerHwnd = uintptr(view.Window())
	view.Navigate(url)
	view.Run()
}

// documentsDir: la carpeta "Documentos" del usuario, aunque esté movida (OneDrive, otro disco).
func documentsDir() string {
	buf := make([]uint16, 520)
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("SHGetFolderPathW").Call(0, 5, 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

// pickFile muestra el diálogo "Abrir" de Windows. Devuelve "" si se cancela.
func pickFile(kind string, en bool) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	title, filter, start := tr(en, "Abrir Option File (KONAMI-WIN32PES5OPT o WE9...OPT)", "Open Option File (KONAMI-WIN32PES5OPT o WE9...OPT)"), tr(en, "Todos los archivos (*.*)\x00*.*\x00\x00", "All files (*.*)\x00*.*\x00\x00"), ""
	switch kind {
	case "sles":
		title, filter = tr(en, "Abrir SLES de PES5 / WE9 (PlayStation 2)", "Open SLES of PES5 / WE9 (PlayStation 2)"), tr(en, "PlayStation 2 (SLES*;SLUS*;SLPM*)\x00SLES*;SLUS*;SLPM*\x00Todos los archivos (*.*)\x00*.*\x00\x00", "PlayStation 2 (SLES*;SLUS*;SLPM*)\x00SLES*;SLUS*;SLPM*\x00All files (*.*)\x00*.*\x00\x00")
	case "over":
		title, filter = tr(en, "Abrir OVER.AFS", "Open OVER.AFS"), "AFS (*.afs)\x00*.afs\x00\x00"
	case "exe":
		title, filter, start = tr(en, "Abrir pes5.exe o we9.exe", "Open pes5.exe o we9.exe"), tr(en, "Ejecutable (*.exe)\x00*.exe\x00\x00", "Executable (*.exe)\x00*.exe\x00\x00"), filepath.Dir(baseDir)
	case "afs":
		title, filter, start = tr(en, "Abrir 0_text.afs", "Open 0_text.afs"), "AFS (*.afs)\x00*.afs\x00\x00", filepath.Join(filepath.Dir(baseDir), "dat")
	case "of2":
		title, filter = tr(en, "Abrir memory card de PCSX2 u Option File de PlayStation 2", "Open PCSX2 memory card or PlayStation 2 Option File"), tr(en, "Memory card y partidas (*.ps2;*.psu;*.xps)\x00*.ps2;*.psu;*.xps\x00Todos los archivos (*.*)\x00*.*\x00\x00", "Memory cards and saves (*.ps2;*.psu;*.xps)\x00*.ps2;*.psu;*.xps\x00All files (*.*)\x00*.*\x00\x00")
		if d := documentsDir(); d != "" {
			start = filepath.Join(d, "PCSX2", "memcards")
		}
	default:
		if d := documentsDir(); d != "" {
			start = filepath.Join(d, "KONAMI")
			if of := findOption(); of != "" {
				start = filepath.Dir(of)
			}
		}
	}
	buf := make([]uint16, 4096)
	f := utf16.Encode([]rune(filter))
	t, _ := syscall.UTF16PtrFromString(title)
	ofn := openFileName{hwndOwner: ownerHwnd, lpstrFilter: &f[0], lpstrFile: &buf[0], nMaxFile: uint32(len(buf)), lpstrTitle: t,
		flags: 0x00080000 | 0x00001000 | 0x00000800 | 0x00000004 | 0x00000008}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if st, e := os.Stat(start); start != "" && e == nil && st.IsDir() {
		ofn.lpstrInitialDir, _ = syscall.UTF16PtrFromString(start)
	}
	r, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(f)
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// tr elige el texto de los dialogos segun el idioma del editor.
func tr(en bool, es, english string) string {
	if en {
		return english
	}
	return es
}

func showError(message string) {
	text, _ := syscall.UTF16PtrFromString(message)
	title, _ := syscall.UTF16PtrFromString(appTitle)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}

// spanishUI: true si Windows esta en espanol (avisos anteriores a la ventana).
func spanishUI() bool {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	return id&0x3ff == 0x0a
}

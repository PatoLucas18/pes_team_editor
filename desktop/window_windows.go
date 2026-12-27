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
	dataDir := filepath.Join(root, "PESTeamEditor", "WebView2")
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		showError("No pude preparar los datos de WebView2:\r\n" + err.Error())
		return
	}
	view := webview.NewWithOptions(webview.WebViewOptions{
		DataPath: dataDir, AutoFocus: true,
		WindowOptions: webview.WindowOptions{Title: appTitle, Width: 1500, Height: 950, Center: true},
	})
	if view == nil {
		showError("No se pudo iniciar WebView2. Instala Microsoft Edge WebView2 Runtime y vuelve a abrir PES Team Editor.")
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
func pickFile(kind string) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	title, filter, start := "Abrir Option File (KONAMI-WIN32PES6OPT)", "Todos los archivos (*.*)\x00*.*\x00\x00", ""
	switch kind {
	case "sles":
		title, filter = "Abrir SLES de PES6 (PlayStation 2)", "PlayStation 2 (SLES*;SLUS*;SLPM*)\x00SLES*;SLUS*;SLPM*\x00Todos los archivos (*.*)\x00*.*\x00\x00"
	case "over":
		title, filter = "Abrir OVER.AFS", "AFS (*.afs)\x00*.afs\x00\x00"
	case "exe":
		title, filter, start = "Abrir pes6.exe", "Ejecutable (*.exe)\x00*.exe\x00\x00", filepath.Dir(baseDir)
	case "afs":
		title, filter, start = "Abrir 0_text.afs", "AFS (*.afs)\x00*.afs\x00\x00", filepath.Join(filepath.Dir(baseDir), "dat")
	case "sles":
		title, filter = "Abrir SLES de PES6 (PlayStation 2)", "PlayStation 2 (SLES*;SLUS*;SLPM*)\x00SLES*;SLUS*;SLPM*\x00Todos los archivos (*.*)\x00*.*\x00\x00"
	case "over":
		title, filter = "Abrir OVER.AFS", "AFS (*.afs)\x00*.afs\x00\x00"
	case "of2":
		title = "Abrir Option File de PlayStation 2"
	default:
		if d := documentsDir(); d != "" {
			start = filepath.Join(d, "KONAMI", "Pro Evolution Soccer 6", "save", "folder1")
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

func showError(message string) {
	text, _ := syscall.UTF16PtrFromString(message)
	title, _ := syscall.UTF16PtrFromString(appTitle)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}

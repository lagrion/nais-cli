package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/atotto/clipboard"
)

// loginURL is the platform's public login page. The demo only opens it in the
// user's browser; it sends nothing there and reads nothing back.
const loginURL = "https://lab.nais.re.kr/login"

// Variables so tests can replace everything that reaches outside the program.
var (
	openBrowser           = systemBrowser
	copyText              = clipboard.WriteAll
	ask                   = runPrompt
	sleep                 = time.Sleep
	stdin       io.Reader = os.Stdin
)

func systemBrowser(url string) error {
	name, args := "xdg-open", []string{url}
	switch runtime.GOOS {
	case "darwin":
		name = "open"
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	}
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	// A launcher that fails does so at once; one that keeps running is fine.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(2 * time.Second):
		return nil
	}
}

func openFailed() string {
	return tr("브라우저를 열지 못했습니다. 위 주소를 직접 열어 주십시오.", "Could not open a browser. Open the address above yourself.")
}

// loginCLI plays the login as plain text, for people at a terminal.
func loginCLI(w io.Writer, web bool) error {
	cancelled := &cliError{Code: "cancelled", Message: tr("로그인을 취소했습니다.", "Login was cancelled."), Help: "nais auth login --help"}
	complete := func() {
		fmt.Fprintln(w, promptDone.Render("✓")+" "+tr("인증이 끝났습니다. (데모: 실제 로그인은 아닙니다)", "Authentication complete. (demo: not a real login)"))
	}
	if !web {
		choice, err := ask(tr("어떻게 로그인하시겠습니까?", "How would you like to log in?"),
			tr("브라우저로 로그인", "Log in with a web browser"), tr("토큰 붙여넣기", "Paste an authentication token"))
		if errors.Is(err, errCancelled) {
			return cancelled
		} else if err != nil {
			return err
		}
		if choice == 1 {
			fmt.Fprintln(w, promptMark.Render("!")+" "+tr("데모이므로 실제 토큰은 넣지 마십시오. 저장하거나 전송하지 않습니다.", "This is a demo: do not paste a real token. Nothing is stored or sent."))
			if _, err := ask(tr("토큰을 붙여넣어 주십시오:", "Paste your authentication token:")); errors.Is(err, errCancelled) {
				return cancelled
			} else if err != nil {
				return err
			}
			complete()
			return nil
		}
	}
	code := promptBold.Render(demoCode)
	if copyText(demoCode) == nil {
		fmt.Fprintf(w, "\n%s "+tr("일회용 코드(%s)를 클립보드에 복사했습니다", "One-time code (%s) copied to clipboard")+"\n", promptMark.Render("!"), code)
	} else {
		fmt.Fprintf(w, "\n%s "+tr("먼저 일회용 코드를 복사해 주십시오: %s", "First copy your one-time code: %s")+"\n", promptMark.Render("!"), code)
	}
	fmt.Fprintln(w, "  "+codeHint())
	fmt.Fprintf(w, tr("%s를 누르면 브라우저에서 %s 페이지가 열립니다... ", "%s to open %s in your browser... "), promptBold.Render(tr("Enter", "Press Enter")), loginURL)
	if _, err := bufio.NewReader(stdin).ReadString('\n'); err != nil {
		fmt.Fprintln(w)
		return cancelled
	}
	if err := openBrowser(loginURL); err != nil {
		fmt.Fprintln(w, promptMark.Render("!")+" "+openFailed())
	}
	sleep(approvalFrames * loginFrame)
	complete()
	return nil
}

package daemon

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/updater"
)

func updateCommand(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	checkOnly := fs.Bool("check", false, "Chỉ kiểm tra phiên bản mới, không tải và cài đặt")
	yes := fs.Bool("y", false, "Tự động xác nhận cập nhật")
	yesLong := fs.Bool("yes", false, "Tự động xác nhận cập nhật")
	targetVersion := fs.String("version", "", "Cài đặt đúng phiên bản/tag chỉ định")
	force := fs.Bool("force", false, "Ép cập nhật kể cả khi cùng phiên bản")

	fs.Usage = func() {
		fmt.Println(`Usage: aenode update [flags]

Flags:
  --check            Chỉ kiểm tra phiên bản mới, không cập nhật
  -y, --yes          Bỏ qua bước hỏi xác nhận
  --version <tag>    Cài đặt đúng tag chỉ định (vd: v1.2.1)
  --force            Ép cập nhật kể cả khi đang ở phiên bản đó`)
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	autoYes := *yes || *yesLong

	client := updater.NewClient()
	ctx := context.Background()

	fmt.Println("Đang kiểm tra phiên bản mới...")
	res, err := client.Check(ctx, *targetVersion)
	if err != nil {
		return err
	}

	fmt.Printf("Hiện tại: %s\n", res.CurrentVersion)
	fmt.Printf("Mục tiêu: %s (%s)\n", res.LatestVersion, res.ReleaseURL)

	if !res.HasUpdate && !res.SameVersionDiffHash && !*force {
		fmt.Println("aenode đã ở phiên bản mới nhất.")
		return nil
	}

	if res.SameVersionDiffHash && !res.HasUpdate {
		fmt.Println("Phát hiện bản phát hành cùng tag nhưng khác SHA256.")
	}

	if *checkOnly {
		if res.HasUpdate {
			fmt.Printf("Có bản cập nhật mới: %s -> %s. Chạy `aenode update` để cài đặt.\n", res.CurrentVersion, res.LatestVersion)
		}
		return nil
	}

	if !autoYes {
		if !isStdinTerminal() {
			return fmt.Errorf("không có TTY để xác nhận; vui lòng truyền cờ -y để tự động cập nhật")
		}
		fmt.Printf("Tiếp tục cập nhật %s -> %s? [y/N]: ", res.CurrentVersion, res.LatestVersion)
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		ans := strings.ToLower(strings.TrimSpace(line))
		if ans != "y" && ans != "yes" {
			fmt.Println("Đã hủy cập nhật.")
			return nil
		}
	}

	exePath, exeDir, err := resolveExe()
	if err != nil {
		return err
	}

	fmt.Printf("Đang tải %s...\n", res.AssetName)
	var lastPrintedStage string
	stagedBin, stagedEnv, err := client.DownloadAndStage(ctx, res, exeDir, func(p updater.Progress) {
		switch p.Stage {
		case "downloading":
			if p.TotalBytes > 0 {
				fmt.Printf("\rĐang tải: %3d%% (%s / %s)", p.Percent, formatBytesCLI(p.DownloadedBytes), formatBytesCLI(p.TotalBytes))
			} else {
				fmt.Printf("\rĐang tải: %s", formatBytesCLI(p.DownloadedBytes))
			}
			lastPrintedStage = "downloading"
		case "verifying":
			if lastPrintedStage == "downloading" {
				fmt.Println()
			}
			fmt.Println("Đang xác minh SHA256...")
			lastPrintedStage = "verifying"
		}
	})
	if err != nil {
		if lastPrintedStage == "downloading" {
			fmt.Println()
		}
		return err
	}

	wasRunning := IsServiceRunning()
	if wasRunning {
		fmt.Println("Đang dừng service aenode để cập nhật...")
		if err := stopService(); err != nil {
			_ = os.Remove(stagedBin)
			if stagedEnv != "" {
				_ = os.Remove(stagedEnv)
			}
			return fmt.Errorf("dừng service thất bại: %w", err)
		}
	}

	backupPath, err := updater.ApplyBinary(exePath, stagedBin, stagedEnv)
	if err != nil {
		if wasRunning {
			_ = startService()
		}
		return fmt.Errorf("thay binary thất bại: %w", err)
	}

	if wasRunning {
		fmt.Println("Đang khởi động lại service aenode...")
		cmd := exec.Command(exePath, "start")
		cmd.Dir = filepath.Dir(exePath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if startErr := cmd.Run(); startErr != nil {
			fmt.Fprintf(os.Stderr, "Khởi động lại bản mới thất bại (%v), đang khôi phục bản cũ...\n", startErr)
			if rbErr := updater.RollbackBinary(exePath, backupPath); rbErr != nil {
				return fmt.Errorf("khởi động bản mới thất bại (%v) và khôi phục cũng thất bại (%v)", startErr, rbErr)
			}
			rbCmd := exec.Command(exePath, "start")
			rbCmd.Dir = filepath.Dir(exePath)
			_ = rbCmd.Run()
			return fmt.Errorf("khởi động bản mới thất bại, đã khôi phục bản cũ: %w", startErr)
		}
	}

	updater.CleanupOldBinary(exePath)
	fmt.Printf("Cập nhật hoàn tất: %s -> %s\n", res.CurrentVersion, res.LatestVersion)
	if !wasRunning {
		fmt.Println("Nếu aenode đang chạy trực tiếp trên terminal khác, hãy khởi động lại để áp dụng bản mới.")
	}
	return nil
}

func isStdinTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func formatBytesCLI(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

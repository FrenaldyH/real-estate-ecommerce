package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/dto"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/repository"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/service"
	"github.com/gin-gonic/gin/binding"
	"golang.org/x/term"
	"gorm.io/gorm"
)

// createOwner asks for the account data in the terminal and stores a site owner.
// The password is typed here, unseen, so it never ends up in a file, a log or the shell history.
func createOwner(db *gorm.DB) error {
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		return errors.New("jalankan perintah ini di terminal (docker compose exec atau run, tanpa -T)")
	}
	req, err := askOwner(os.Stdin, os.Stdout, func() (string, error) {
		b, err := term.ReadPassword(stdin)
		fmt.Println()
		return string(b), err
	})
	if err != nil {
		return err
	}
	owner, err := service.NewUserService(repository.NewUserRepository(db)).CreateOwner(req)
	if err != nil {
		return err
	}
	fmt.Printf("Akun owner %q sudah dibuat.\n", owner.Username)
	return nil
}

// askOwner reads the account data and applies the same rules as normal registration.
func askOwner(in io.Reader, out io.Writer, readPassword func() (string, error)) (dto.CreateUserRequest, error) {
	var req dto.CreateUserRequest
	lines := bufio.NewReader(in)
	for _, q := range []struct {
		label string
		value *string
	}{
		{"Username", &req.Username},
		{"Nama lengkap", &req.FullName},
		{"Email", &req.Email},
		{"Nomor HP", &req.PhoneNumber},
		{"NIK (16 angka)", &req.NIK},
	} {
		fmt.Fprint(out, q.label+": ")
		line, err := lines.ReadString('\n')
		if err != nil {
			return req, err
		}
		*q.value = strings.TrimSpace(line)
	}

	fmt.Fprint(out, "Password (minimal 8 karakter, tidak terlihat saat diketik): ")
	password, err := readPassword()
	if err != nil {
		return req, err
	}
	fmt.Fprint(out, "Ulangi password: ")
	again, err := readPassword()
	if err != nil {
		return req, err
	}
	if password != again {
		return req, errors.New("kedua password berbeda")
	}
	req.Password = password
	return req, binding.Validator.ValidateStruct(req)
}

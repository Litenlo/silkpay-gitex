package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func runSettlementCommand(args []string, output io.Writer) error {
	if len(args) != 4 || args[0] != "record-demo-settlement" {
		return errors.New("usage: record-demo-settlement DEMO-<event> <agreement-reference> <sequence>")
	}
	sequence, err := strconv.Atoi(args[3])
	if err != nil {
		return errInvalidSettlement
	}
	path := os.Getenv("SILKPAY_DB")
	if path == "" {
		return errors.New("set SILKPAY_DB to the existing synthetic stand database")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("SILKPAY_DB must identify an existing synthetic stand database file")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	uriPath := filepath.ToSlash(absolute)
	if filepath.VolumeName(absolute) != "" && uriPath[0] != '/' {
		uriPath = "/" + uriPath
	}
	// mode=rw refuses to create a database; the service alone owns migrations.
	dsn := url.URL{Scheme: "file", Path: uriPath, RawQuery: "mode=rw"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	settlement, created, err := recordSyntheticSettlement(ctx, db, args[1], args[2], sequence, time.Now)
	if err != nil {
		return fmt.Errorf("record synthetic settlement: %w", err)
	}
	status := "already_recorded"
	if created {
		status = "created"
	}
	return json.NewEncoder(output).Encode(struct {
		Status     string                `json:"status"`
		Settlement installmentSettlement `json:"settlement"`
	}{status, settlement})
}

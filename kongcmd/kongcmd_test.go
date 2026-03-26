package kongcmd_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/Songmu/skillsmith"
	"github.com/Songmu/skillsmith/kongcmd"
)

var testSkillFS = fstest.MapFS{
	"demo-skill/SKILL.md": {
		Data: []byte(`---
name: demo-skill
description: A demonstration skill
license: MIT
---
# demo-skill

Teaches the agent how to use demo.
`),
	},
}

func newTestSmith(t *testing.T) *skillsmith.Smith {
	t.Helper()
	s, err := skillsmith.New("testtool", "v1.0.0", testSkillFS)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func TestCommands_Run_List(t *testing.T) {
	s := newTestSmith(t)
	cmds := &kongcmd.Commands{List: &kongcmd.ListOption{}}
	if err := cmds.Run(t.Context(), s); err != nil {
		t.Fatalf("Run list: %v", err)
	}
}

func TestCommands_Run_Install(t *testing.T) {
	s := newTestSmith(t)
	dir := t.TempDir()
	cmds := &kongcmd.Commands{
		Install: &kongcmd.ModifyOption{Prefix: dir, DryRun: true},
	}
	if err := cmds.Run(t.Context(), s); err != nil {
		t.Fatalf("Run install: %v", err)
	}
}

func TestCommands_Run_Status(t *testing.T) {
	s := newTestSmith(t)
	dir := t.TempDir()
	cmds := &kongcmd.Commands{
		Status: &kongcmd.StatusOption{Prefix: dir},
	}
	if err := cmds.Run(t.Context(), s); err != nil {
		t.Fatalf("Run status: %v", err)
	}
}

func TestCommands_Run_Update(t *testing.T) {
	s := newTestSmith(t)
	dir := t.TempDir()

	// Install first.
	installCmds := &kongcmd.Commands{
		Install: &kongcmd.ModifyOption{Prefix: dir},
	}
	if err := installCmds.Run(context.Background(), s); err != nil {
		t.Fatalf("install: %v", err)
	}

	// Update (same version, should skip).
	cmds := &kongcmd.Commands{
		Update: &kongcmd.ModifyOption{Prefix: dir},
	}
	if err := cmds.Run(t.Context(), s); err != nil {
		t.Fatalf("Run update: %v", err)
	}
}

func TestCommands_Run_Reinstall(t *testing.T) {
	s := newTestSmith(t)
	dir := t.TempDir()

	// Install first.
	installCmds := &kongcmd.Commands{
		Install: &kongcmd.ModifyOption{Prefix: dir},
	}
	if err := installCmds.Run(context.Background(), s); err != nil {
		t.Fatalf("install: %v", err)
	}

	cmds := &kongcmd.Commands{
		Reinstall: &kongcmd.ModifyOption{Prefix: dir},
	}
	if err := cmds.Run(t.Context(), s); err != nil {
		t.Fatalf("Run reinstall: %v", err)
	}
}

func TestCommands_Run_Uninstall(t *testing.T) {
	s := newTestSmith(t)
	dir := t.TempDir()

	// Install first.
	installCmds := &kongcmd.Commands{
		Install: &kongcmd.ModifyOption{Prefix: dir},
	}
	if err := installCmds.Run(context.Background(), s); err != nil {
		t.Fatalf("install: %v", err)
	}

	cmds := &kongcmd.Commands{
		Uninstall: &kongcmd.ModifyOption{Prefix: dir},
	}
	if err := cmds.Run(t.Context(), s); err != nil {
		t.Fatalf("Run uninstall: %v", err)
	}
}

func TestCommands_Run_NoSubcommand(t *testing.T) {
	s := newTestSmith(t)
	cmds := &kongcmd.Commands{}
	if err := cmds.Run(t.Context(), s); err == nil {
		t.Error("expected error for no subcommand, got nil")
	}
}

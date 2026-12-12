// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !windows

package api

// documentsDirs is empty here: nothing is offered outside Windows.
// A variable so tests can point it elsewhere.
var documentsDirs = func() []string { return nil }

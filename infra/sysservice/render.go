package sysservice

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"sort"
	"strings"
)

// RenderSystemdUnit generates a systemd .service unit file from spec.
// It validates spec and prevents directive injection via newlines or NUL bytes.
func RenderSystemdUnit(spec ServiceSpec) (string, error) {
	if err := spec.Validate(); err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("[Unit]\n")
	desc := spec.Description
	if desc == "" {
		desc = spec.DisplayName
	}
	if desc == "" {
		desc = spec.Name
	}
	fmt.Fprintf(&b, "Description=%s\n", escapeSystemdValue(desc))
	b.WriteString("After=network-online.target\n")
	b.WriteString("Wants=network-online.target\n\n")

	b.WriteString("[Service]\n")
	b.WriteString("Type=simple\n")

	execParts := make([]string, 0, 1+len(spec.Args))
	execParts = append(execParts, quoteSystemdArg(spec.Executable))
	for _, arg := range spec.Args {
		execParts = append(execParts, quoteSystemdArg(arg))
	}
	fmt.Fprintf(&b, "ExecStart=%s\n", strings.Join(execParts, " "))

	if spec.WorkingDir != "" {
		fmt.Fprintf(&b, "WorkingDirectory=%s\n", escapeSystemdValue(spec.WorkingDir))
	}

	if len(spec.Env) > 0 {
		keys := sortedKeys(spec.Env)
		for _, k := range keys {
			fmt.Fprintf(&b, "Environment=%s\n", quoteSystemdArg(k+"="+spec.Env[k]))
		}
	}

	fmt.Fprintf(&b, "Restart=%s\n", spec.effectiveRestartPolicy())
	if spec.RestartSec > 0 {
		fmt.Fprintf(&b, "RestartSec=%d\n", spec.RestartSec)
	}

	if spec.StdoutLog != "" {
		fmt.Fprintf(&b, "StandardOutput=append:%s\n", escapeSystemdValue(spec.StdoutLog))
	}
	if spec.StderrLog != "" {
		fmt.Fprintf(&b, "StandardError=append:%s\n", escapeSystemdValue(spec.StderrLog))
	}

	b.WriteString("\n[Install]\n")
	if spec.UserScope {
		b.WriteString("WantedBy=default.target\n")
	} else {
		b.WriteString("WantedBy=multi-user.target\n")
	}

	return b.String(), nil
}

// RenderLaunchdPlist generates a valid macOS launchd XML property list (.plist)
// from spec. All string values are safely XML-escaped.
func RenderLaunchdPlist(spec ServiceSpec) (string, error) {
	if err := spec.Validate(); err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0">` + "\n")
	b.WriteString("<dict>\n")

	b.WriteString("\t<key>Label</key>\n")
	fmt.Fprintf(&b, "\t<string>%s</string>\n", escapeXML(spec.Name))

	b.WriteString("\t<key>ProgramArguments</key>\n")
	b.WriteString("\t<array>\n")
	fmt.Fprintf(&b, "\t\t<string>%s</string>\n", escapeXML(spec.Executable))
	for _, arg := range spec.Args {
		fmt.Fprintf(&b, "\t\t<string>%s</string>\n", escapeXML(arg))
	}
	b.WriteString("\t</array>\n")

	if spec.WorkingDir != "" {
		b.WriteString("\t<key>WorkingDirectory</key>\n")
		fmt.Fprintf(&b, "\t<string>%s</string>\n", escapeXML(spec.WorkingDir))
	}

	if len(spec.Env) > 0 {
		b.WriteString("\t<key>EnvironmentVariables</key>\n")
		b.WriteString("\t<dict>\n")
		for _, k := range sortedKeys(spec.Env) {
			fmt.Fprintf(&b, "\t\t<key>%s</key>\n", escapeXML(k))
			fmt.Fprintf(&b, "\t\t<string>%s</string>\n", escapeXML(spec.Env[k]))
		}
		b.WriteString("\t</dict>\n")
	}

	b.WriteString("\t<key>RunAtLoad</key>\n")
	b.WriteString("\t<true/>\n")

	switch spec.effectiveRestartPolicy() {
	case RestartAlways:
		b.WriteString("\t<key>KeepAlive</key>\n")
		b.WriteString("\t<true/>\n")
	case RestartOnFailure:
		b.WriteString("\t<key>KeepAlive</key>\n")
		b.WriteString("\t<dict>\n")
		b.WriteString("\t\t<key>SuccessfulExit</key>\n")
		b.WriteString("\t\t<false/>\n")
		b.WriteString("\t</dict>\n")
	case RestartNo:
		b.WriteString("\t<key>KeepAlive</key>\n")
		b.WriteString("\t<false/>\n")
	}

	if spec.RestartSec > 0 {
		b.WriteString("\t<key>ThrottleInterval</key>\n")
		fmt.Fprintf(&b, "\t<integer>%d</integer>\n", spec.RestartSec)
	}

	if spec.StdoutLog != "" {
		b.WriteString("\t<key>StandardOutPath</key>\n")
		fmt.Fprintf(&b, "\t<string>%s</string>\n", escapeXML(spec.StdoutLog))
	}
	if spec.StderrLog != "" {
		b.WriteString("\t<key>StandardErrorPath</key>\n")
		fmt.Fprintf(&b, "\t<string>%s</string>\n", escapeXML(spec.StderrLog))
	}

	b.WriteString("</dict>\n")
	b.WriteString("</plist>\n")

	return b.String(), nil
}

func escapeSystemdValue(s string) string {
	// Escape % as %% to avoid unintended systemd specifier expansion in text values.
	return strings.ReplaceAll(s, "%", "%%")
}

func quoteSystemdArg(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, `%`, `%%`)
	if strings.ContainsAny(s, " \t'\"\\;") {
		return `"` + s + `"`
	}
	return s
}

func escapeXML(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

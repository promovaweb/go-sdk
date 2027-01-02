// Package chromium implements pdf.Renderer using local Linux server binaries
// (Chromium, Google Chrome Headless, Playwright CLI, or Puppeteer CLI) with an
// injectable CommandRunner, zero shell invocation (no sh -c), and full offline
// testability.
package chromium

// SPDX-License-Identifier: GPL-3.0-only
//
// 1.0.9: historia rozmowy CW (dymki odebrane/nadane, separatory „Koniec QSO”) zapisywana w
// %APPDATA%\sTRXdr\cw-rozmowa.json – przetrwa restart, do wyczyszczenia przyciskiem w zakładce CW.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type cwChatEntry struct {
	K   string `json:"k"` // rx | tx | sep
	T   string `json:"t,omitempty"`
	Ts  int64  `json:"ts"`
	F   int64  `json:"f,omitempty"`
	Dx  string `json:"dx,omitempty"`
	Wpm int    `json:"wpm,omitempty"`
	Fr  string `json:"fr,omitempty"` // 3.2.0: kto nadaje (rx)
	To  string `json:"to,omitempty"` // do kogo
	G   bool   `json:"g,omitempty"`  // nadawca zgadnięty
}

const cwChatMax = 3000

var cwChatMu sync.Mutex

func cwChatPath() string { return filepath.Join(dataDir(), "cw-rozmowa.json") }

func cwChatLoad() []cwChatEntry {
	cwChatMu.Lock()
	defer cwChatMu.Unlock()
	var es []cwChatEntry
	if b, err := os.ReadFile(cwChatPath()); err == nil {
		json.Unmarshal(b, &es)
	}
	return es
}

func cwChatStore(es []cwChatEntry) error {
	var ok []cwChatEntry
	for _, e := range es {
		if e.K != "rx" && e.K != "tx" && e.K != "sep" {
			continue
		}
		if len(e.T) > 4000 {
			e.T = e.T[:4000]
		}
		ok = append(ok, e)
	}
	if len(ok) > cwChatMax {
		ok = ok[len(ok)-cwChatMax:]
	}
	cwChatMu.Lock()
	defer cwChatMu.Unlock()
	if len(ok) == 0 {
		err := os.Remove(cwChatPath())
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	b, err := json.Marshal(ok)
	if err != nil {
		return err
	}
	tmp := cwChatPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, cwChatPath())
}

// handleCwChat: cwChatGet / cwChatSave {chat:[…]} (pusty = wyczyszczenie). Tylko PC.
func handleCwChat(c *Client, cmd string, raw []byte) bool {
	if !c.Local {
		return true
	}
	switch cmd {
	case "cwChatGet":
		c.SendText(jsonMsg(map[string]any{"type": "cwChat", "chat": cwChatLoad()}))
	case "cwChatSave":
		var x struct {
			Chat []cwChatEntry `json:"chat"`
		}
		if json.Unmarshal(raw, &x) == nil {
			if err := cwChatStore(x.Chat); err != nil {
				c.SendText(toast("save_err", err.Error()))
			}
		}
	default:
		return false
	}
	return true
}

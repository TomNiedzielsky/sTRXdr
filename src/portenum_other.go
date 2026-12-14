// SPDX-License-Identifier: GPL-3.0-only
//go:build !darwin

package main

import "go.bug.st/serial/enumerator"

// detailedPorts: porty szeregowe z VID/PID (Windows, Linux) – enumerator go.bug.st.
func detailedPorts() ([]portInfo, error) {
	det, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	out := make([]portInfo, 0, len(det))
	for _, p := range det {
		pi := portInfo{Name: p.Name, Product: p.Product}
		if p.IsUSB {
			pi.VID, pi.PID = p.VID, p.PID
		}
		out = append(out, pi)
	}
	return out, nil
}

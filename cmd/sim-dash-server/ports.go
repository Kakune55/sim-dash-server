package main

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

func detectDashboardPort(baudRate int) (string, error) {
	ports, err := listProbePorts()
	if err != nil {
		return "", fmt.Errorf("list serial ports: %w", err)
	}
	if len(ports) == 0 {
		return "", errors.New("no serial ports found; set SIM_DASH_PORT manually, for example COM9")
	}

	log.Printf("SIM_DASH_PORT is not set; probing %d serial port(s): %s", len(ports), strings.Join(portNames(ports), ", "))
	for _, candidate := range ports {
		client := NewSerialClient(candidate.Name, baudRate)
		if err := client.OpenForProbe(); err != nil {
			log.Printf("probe %s failed to open: %v", candidate.Name, err)
			continue
		}

		err := client.ProbePing()
		client.Close()
		if err != nil {
			log.Printf("probe %s no dashboard response: %v", candidate.Name, err)
			continue
		}

		log.Printf("detected dashboard on %s", candidate.Name)
		return candidate.Name, nil
	}

	return "", fmt.Errorf("dashboard not found on serial ports: %s; set SIM_DASH_PORT manually if needed", strings.Join(portNames(ports), ", "))
}

type probePort struct {
	Name  string
	IsUSB bool
	Label string
}

func listProbePorts() ([]probePort, error) {
	details, err := enumerator.GetDetailedPortsList()
	if err == nil {
		ports := make([]probePort, 0, len(details))
		for _, detail := range details {
			label := detail.Name
			if detail.IsUSB {
				usbName := strings.TrimSpace(strings.Join([]string{detail.Manufacturer, detail.Product}, " "))
				if usbName != "" {
					label = fmt.Sprintf("%s(%s)", detail.Name, usbName)
				}
			}
			ports = append(ports, probePort{Name: detail.Name, IsUSB: detail.IsUSB, Label: label})
		}
		sort.SliceStable(ports, func(i, j int) bool {
			if ports[i].IsUSB != ports[j].IsUSB {
				return ports[i].IsUSB
			}
			return naturalPortLess(ports[i].Name, ports[j].Name)
		})
		return ports, nil
	}

	names, err := serial.GetPortsList()
	if err != nil {
		return nil, err
	}
	ports := make([]probePort, 0, len(names))
	for _, name := range names {
		ports = append(ports, probePort{Name: name, Label: name})
	}
	sort.SliceStable(ports, func(i, j int) bool {
		return naturalPortLess(ports[i].Name, ports[j].Name)
	})
	return ports, nil
}

func portNames(ports []probePort) []string {
	names := make([]string, 0, len(ports))
	for _, port := range ports {
		if port.Label != "" {
			names = append(names, port.Label)
		} else {
			names = append(names, port.Name)
		}
	}
	return names
}

func naturalPortLess(left, right string) bool {
	leftPrefix, leftNumber := splitPortNumber(left)
	rightPrefix, rightNumber := splitPortNumber(right)
	if strings.EqualFold(leftPrefix, rightPrefix) && leftNumber >= 0 && rightNumber >= 0 {
		return leftNumber < rightNumber
	}
	return left < right
}

func splitPortNumber(name string) (string, int) {
	i := len(name)
	for i > 0 && name[i-1] >= '0' && name[i-1] <= '9' {
		i--
	}
	if i == len(name) {
		return name, -1
	}
	number, err := strconv.Atoi(name[i:])
	if err != nil {
		return name, -1
	}
	return name[:i], number
}

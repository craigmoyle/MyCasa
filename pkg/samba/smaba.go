/*
 * @Author: LinkLeong link@icewhale.org
 * @Date: 2022-07-27 10:35:29
 * @LastEditors: LinkLeong
 * @LastEditTime: 2022-08-01 13:56:44
 * @FilePath: /CasaOS/pkg/samba/smaba.go
 * @Description:
 * @Website: https://www.casaos.io
 * Copyright (c) 2022 by icewhale, All Rights Reserved.
 */
package samba

import (
	"net"
	"strings"

	"github.com/hirochachacha/go-smb2"
)

//get share name list
func GetSambaSharesList(host, port, username, password string) ([]string, error) {
	conn, err := net.Dial("tcp", host+":"+port)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	d := &smb2.Dialer{
		Initiator: &smb2.NTLMInitiator{
			User:     username,
			Password: password,
		},
	}

	s, err := d.Dial(conn)
	if err != nil {
		return nil, err
	}
	defer s.Logoff()
	names, err := s.ListSharenames()
	if err != nil {
		return nil, err
	}
	return safeShareNames(names), nil
}

// safeShareNames drops names the server could use to mount outside /mnt/<host>/.
func safeShareNames(names []string) []string {
	safe := []string{}
	for _, n := range names {
		if n != "" && n != "." && n != ".." && !strings.ContainsAny(n, `/\`) {
			safe = append(safe, n)
		}
	}
	return safe
}

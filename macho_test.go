// Copyright (C) 2019-2026 GoRE Authors.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gore

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/blacktop/go-macho"
	"github.com/blacktop/go-macho/types"
	"github.com/stretchr/testify/require"
)

func TestOpenMachODSYM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program")
	dir := filepath.Join(path+".dSYM", "Contents", "Resources", "DWARF")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	id := types.UUID{1, 2, 3}
	image := new(macho.File)
	image.CPU = types.CPUArm64
	_, err := OpenMachODSYM(path, image)
	require.ErrorContains(t, err, "UUID")
	image.Loads = append(image.Loads, &macho.UUID{UUIDCmd: types.UUIDCmd{UUID: id}})
	_, err = OpenMachODSYM(path, image)
	require.ErrorIs(t, err, os.ErrNotExist)

	for _, tc := range []struct {
		name  string
		kind  types.HeaderFileType
		cpu   types.CPU
		uuid  types.UUID
		match bool
	}{
		{"matching", types.MH_DSYM, types.CPUArm64, id, true},
		{"wrong UUID", types.MH_DSYM, types.CPUArm64, types.UUID{4}, false},
		{"wrong architecture", types.MH_DSYM, types.CPUAmd64, id, false},
		{"wrong file type", types.MH_EXECUTE, types.CPUArm64, id, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			cmd := types.UUIDCmd{LoadCmd: types.LC_UUID, Len: 24, UUID: tc.uuid}
			header := types.FileHeader{Magic: types.Magic64, CPU: tc.cpu, Type: tc.kind, NCommands: 1, SizeCommands: cmd.Len}
			require.NoError(t, binary.Write(&buf, binary.LittleEndian, header))
			require.NoError(t, binary.Write(&buf, binary.LittleEndian, cmd))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "program"), buf.Bytes(), 0o600))
			f, err := OpenMachODSYM(path, image)
			if !tc.match {
				require.Error(t, err)
				require.Nil(t, f)
				return
			}
			require.NoError(t, err)
			require.NoError(t, f.Close())
		})
	}
}

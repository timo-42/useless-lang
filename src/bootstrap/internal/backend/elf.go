package backend

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
)

// A single read/execute segment covers the headers and entry code.
// No interpreter, relocations or external linker are needed.
func linuxExecutable(status byte) ([]byte, error) {
	const base = 0x400000
	code := []byte{
		0xbf, status, 0, 0, 0, // mov edi, status
		0xb8, 60, 0, 0, 0, // mov eax, SYS_exit
		0x0f, 0x05, // syscall
	}
	headerSize := binary.Size(elf.Header64{})
	programSize := binary.Size(elf.Prog64{})
	entry := uint64(headerSize + programSize)
	size := entry + uint64(len(code))
	header := elf.Header64{
		Ident: [elf.EI_NIDENT]byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT)},
		Type:  uint16(elf.ET_EXEC), Machine: uint16(elf.EM_X86_64), Version: uint32(elf.EV_CURRENT),
		Entry: base + entry, Phoff: uint64(headerSize), Ehsize: uint16(headerSize),
		Phentsize: uint16(programSize), Phnum: 1,
	}
	program := elf.Prog64{
		Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_X),
		Vaddr: base, Paddr: base, Filesz: size, Memsz: size, Align: 4096,
	}
	var buf bytes.Buffer
	if err := binary.Write(&buf, binary.LittleEndian, header); err != nil {
		return nil, err
	}
	if err := binary.Write(&buf, binary.LittleEndian, program); err != nil {
		return nil, err
	}
	buf.Write(code)
	return buf.Bytes(), nil
}

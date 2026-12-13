package backend

// All section sizes, indices and signed i32 constants in this subset fit
// in a single LEB128 byte. The only possible constants are 0 and 1.
func wasmModule(status byte) []byte {
	return []byte{
		0, 'a', 's', 'm', 1, 0, 0, 0,
		1, 5, 1, 0x60, 0, 1, 0x7f, // type 0: () -> i32
		3, 2, 1, 0, // function 0 has type 0
		7, 8, 1, 4, 'm', 'a', 'i', 'n', 0, 0, // export function 0
		10, 6, 1, 4, 0, 0x41, status, 0x0b, // no locals, i32.const, end
	}
}

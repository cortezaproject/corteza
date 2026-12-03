package types

// Masked is the connection as a caller reads it: the credentials of its
// params masked.
func (r DmlConnection) Masked() *DmlConnection {
	dup := r.Clone()
	dup.Params.Params = MaskConnectionParams(dup.Params.Params)
	return dup
}

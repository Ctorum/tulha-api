package infra

import "testing"

func TestValidateTypeID(t *testing.T) {
	ok := "item_01h455vb4pex5vsknk084sn02q"
	if err := ValidateTypeID(ok, PrefixItem); err != nil {
		t.Errorf("válido rejeitado: %v", err)
	}
	for _, bad := range []string{"", "item", "item_", "list_01h455vb4pex5vsknk084sn02q", "01h455vb4pex5vsknk084sn02q", "item_zzz", "item_01h455vb4pex5vsknk084sn02q_x"} {
		if ValidateTypeID(bad, PrefixItem) == nil {
			t.Errorf("%q deveria ser inválido", bad)
		}
	}
	if ValidateTypeID(ok, PrefixEvent) == nil {
		t.Error("prefixo errado deveria falhar")
	}
}

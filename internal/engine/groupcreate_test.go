// API WhatsApp BOB - Desenvolvido por Edton Braz.

package engine

import "testing"

func TestGroupCreateOptionsValidate(t *testing.T) {
	ok := []GroupCreateOptions{
		{},
		{MemberAddMode: "admin_add", ShareHistoryMode: "admin_share"},
		{MemberAddMode: "all_member_add", ShareHistoryMode: "all_member_share", Approval: true, Announce: true, Locked: true},
	}
	for _, o := range ok {
		if err := o.validate(); err != nil {
			t.Fatalf("%+v deveria ser válido: %v", o, err)
		}
	}
	bad := []GroupCreateOptions{{MemberAddMode: "todos"}, {ShareHistoryMode: "admins"}}
	for _, o := range bad {
		if err := o.validate(); err == nil {
			t.Fatalf("%+v deveria ser recusado", o)
		}
	}
}

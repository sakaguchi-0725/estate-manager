package store

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type ListMembersInput struct {
	Page     *int
	PageSize *int
}

type ListMembersOutput struct {
	Members   []MemberOutput
	TotalSize int
}

func (u *UseCase) ListMembers(ctx context.Context, in ListMembersInput) (ListMembersOutput, error) {
	a, err := authManager(ctx)
	if err != nil {
		return ListMembersOutput{}, err
	}

	st, err := u.store.GetStore(ctx, a.StoreID)
	if err != nil {
		return ListMembersOutput{}, err
	}

	p := model.NewPagination(in.Page, in.PageSize)
	start := min(p.Offset(), len(st.Staffs))
	end := min(start+p.Limit(), len(st.Staffs))

	out := ListMembersOutput{Members: make([]MemberOutput, 0, end-start), TotalSize: len(st.Staffs)}
	for i := start; i < end; i++ {
		out.Members = append(out.Members, newMemberOutput(&st.Staffs[i]))
	}
	return out, nil
}

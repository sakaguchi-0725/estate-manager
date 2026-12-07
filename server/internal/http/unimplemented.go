package http

import (
	"context"
	"errors"
)

var errNotImplemented = errors.New("http: not implemented")

type Unimplemented struct{}

func (Unimplemented) AdminDeleteSession(context.Context, AdminDeleteSessionRequestObject) (AdminDeleteSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AdminGetSession(context.Context, AdminGetSessionRequestObject) (AdminGetSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AdminCreateSession(context.Context, AdminCreateSessionRequestObject) (AdminCreateSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AdminVerifySession(context.Context, AdminVerifySessionRequestObject) (AdminVerifySessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AdminListStoreApplications(context.Context, AdminListStoreApplicationsRequestObject) (AdminListStoreApplicationsResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AdminGetStoreApplication(context.Context, AdminGetStoreApplicationRequestObject) (AdminGetStoreApplicationResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AdminApproveStoreApplication(context.Context, AdminApproveStoreApplicationRequestObject) (AdminApproveStoreApplicationResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AdminRejectStoreApplication(context.Context, AdminRejectStoreApplicationRequestObject) (AdminRejectStoreApplicationResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyCreateImageUpload(context.Context, AgencyCreateImageUploadRequestObject) (AgencyCreateImageUploadResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyListInquiries(context.Context, AgencyListInquiriesRequestObject) (AgencyListInquiriesResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyGetInquiry(context.Context, AgencyGetInquiryRequestObject) (AgencyGetInquiryResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyListMembers(context.Context, AgencyListMembersRequestObject) (AgencyListMembersResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyCreateMember(context.Context, AgencyCreateMemberRequestObject) (AgencyCreateMemberResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyDeleteMember(context.Context, AgencyDeleteMemberRequestObject) (AgencyDeleteMemberResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyCreateProperty(context.Context, AgencyCreatePropertyRequestObject) (AgencyCreatePropertyResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyGetProperty(context.Context, AgencyGetPropertyRequestObject) (AgencyGetPropertyResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyUpdateProperty(context.Context, AgencyUpdatePropertyRequestObject) (AgencyUpdatePropertyResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyPublishProperty(context.Context, AgencyPublishPropertyRequestObject) (AgencyPublishPropertyResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyUnpublishProperty(context.Context, AgencyUnpublishPropertyRequestObject) (AgencyUnpublishPropertyResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyDeleteSession(context.Context, AgencyDeleteSessionRequestObject) (AgencyDeleteSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyGetSession(context.Context, AgencyGetSessionRequestObject) (AgencyGetSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyCreateSession(context.Context, AgencyCreateSessionRequestObject) (AgencyCreateSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyChangeSessionPassword(context.Context, AgencyChangeSessionPasswordRequestObject) (AgencyChangeSessionPasswordResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyVerifySession(context.Context, AgencyVerifySessionRequestObject) (AgencyVerifySessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyCreateStoreApplication(context.Context, AgencyCreateStoreApplicationRequestObject) (AgencyCreateStoreApplicationResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) ListLines(context.Context, ListLinesRequestObject) (ListLinesResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) GetUser(context.Context, GetUserRequestObject) (GetUserResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) UpdateUser(context.Context, UpdateUserRequestObject) (UpdateUserResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) ListFavorites(context.Context, ListFavoritesRequestObject) (ListFavoritesResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) CreateFavorite(context.Context, CreateFavoriteRequestObject) (CreateFavoriteResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) DeleteFavorite(context.Context, DeleteFavoriteRequestObject) (DeleteFavoriteResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) GetProperty(context.Context, GetPropertyRequestObject) (GetPropertyResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) CreateInquiry(context.Context, CreateInquiryRequestObject) (CreateInquiryResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) DeleteSession(context.Context, DeleteSessionRequestObject) (DeleteSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) GetSession(context.Context, GetSessionRequestObject) (GetSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) CreateSession(context.Context, CreateSessionRequestObject) (CreateSessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) ResendSessionCode(context.Context, ResendSessionCodeRequestObject) (ResendSessionCodeResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) VerifySession(context.Context, VerifySessionRequestObject) (VerifySessionResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) CreateUser(context.Context, CreateUserRequestObject) (CreateUserResponseObject, error) {
	return nil, errNotImplemented
}

func (Unimplemented) AgencyListProperties(context.Context, AgencyListPropertiesRequestObject) (AgencyListPropertiesResponseObject, error) {
	return nil, errNotImplemented
}

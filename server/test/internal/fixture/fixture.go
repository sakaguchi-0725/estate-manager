package fixture

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
)

func InsertStore(t require.TestingT, db *postgres.DB, name string) uuid.UUID {
	var id uuid.UUID
	err := db.GetContext(context.Background(), &id, `
		INSERT INTO stores (name, address, license_authority, license_renewal_count, license_number)
		VALUES ($1, '大阪市淀川区十三本町1-1-1', 27, 1, 12345)
		RETURNING id`, name)
	require.NoError(t, err)
	return id
}

type Staff struct {
	StoreID    uuid.UUID
	CognitoSub uuid.UUID
	LastName   string
	FirstName  string
	Email      string
	Role       string
}

func InsertStaff(t require.TestingT, db *postgres.DB, s *Staff) uuid.UUID {
	var id uuid.UUID
	err := db.GetContext(context.Background(), &id, `
		INSERT INTO staffs (store_id, cognito_sub, last_name, first_name, email, role)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`, s.StoreID, s.CognitoSub, s.LastName, s.FirstName, s.Email, s.Role)
	require.NoError(t, err)
	return id
}

type User struct {
	CognitoSub uuid.UUID
	LastName   string
	FirstName  string
	Email      string
	Phone      string
}

func InsertUser(t require.TestingT, db *postgres.DB, u *User) uuid.UUID {
	var id uuid.UUID
	err := db.GetContext(context.Background(), &id, `
		INSERT INTO users (cognito_sub, last_name, first_name, email, phone)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`, u.CognitoSub, u.LastName, u.FirstName, u.Email, u.Phone)
	require.NoError(t, err)
	return id
}

func InsertAdmin(t require.TestingT, db *postgres.DB, sub uuid.UUID, email string) uuid.UUID {
	var id uuid.UUID
	err := db.GetContext(context.Background(), &id, `
		INSERT INTO admins (cognito_sub, email) VALUES ($1, $2) RETURNING id`, sub, email)
	require.NoError(t, err)
	return id
}

type StoreApplication struct {
	StoreName           string
	LicenseAuthority    int
	LicenseRenewalCount int
	LicenseNumber       int
	ManagerEmail        string
	Status              string
	ReviewerID          *uuid.UUID
	RejectionReason     *string
	StoreID             *uuid.UUID
	CreatedAt           time.Time
}

func InsertStoreApplication(t require.TestingT, db *postgres.DB, a *StoreApplication) uuid.UUID {
	var reviewedAt *time.Time
	if a.ReviewerID != nil {
		reviewedAt = new(a.CreatedAt.Add(time.Hour))
	}
	var id uuid.UUID
	err := db.GetContext(context.Background(), &id, `
		INSERT INTO applications (
			store_name, address, license_authority, license_renewal_count, license_number,
			manager_last_name, manager_first_name, manager_email,
			status, reviewer_id, reviewed_at, rejection_reason, store_id, created_at
		)
		VALUES ($1, '大阪市淀川区十三本町1-1-1', $2, $3, $4, '山田', '太郎', $5, $6, $7, $8, $9, $10, $11)
		RETURNING id`,
		a.StoreName, a.LicenseAuthority, a.LicenseRenewalCount, a.LicenseNumber, a.ManagerEmail,
		a.Status, a.ReviewerID, reviewedAt, a.RejectionReason, a.StoreID, a.CreatedAt)
	require.NoError(t, err)
	return id
}

func InsertFavorite(t require.TestingT, db *postgres.DB, userID, propertyID uuid.UUID, createdAt time.Time) {
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO favorites (user_id, property_id, created_at) VALUES ($1, $2, $3)`, userID, propertyID, createdAt)
	require.NoError(t, err)
}

type NearestStation struct {
	StationID   int64
	WalkMinutes int
}

type Property struct {
	StoreID   uuid.UUID
	Name      string
	Rent      int
	Layout    string
	Published bool
	Stations  []NearestStation
	ImageKeys []string
	CreatedAt time.Time
}

func InsertProperty(t require.TestingT, db *postgres.DB, p *Property) uuid.UUID {
	ctx := context.Background()

	var id uuid.UUID
	err := db.GetContext(ctx, &id, `
		INSERT INTO properties (store_id, name, address, rent, management_fee, deposit, key_money, layout, published, created_at)
		VALUES ($1, $2, '大阪市淀川区十三東1-1-1', $3, 5000, 80000, 80000, $4, $5, $6)
		RETURNING id`, p.StoreID, p.Name, p.Rent, p.Layout, p.Published, p.CreatedAt)
	require.NoError(t, err)

	for _, s := range p.Stations {
		_, err := db.ExecContext(ctx, `
			INSERT INTO property_stations (property_id, station_id, walk_minutes) VALUES ($1, $2, $3)`,
			id, s.StationID, s.WalkMinutes)
		require.NoError(t, err)
	}
	for i, key := range p.ImageKeys {
		_, err := db.ExecContext(ctx, `
			INSERT INTO property_images (property_id, storage_key, display_order) VALUES ($1, $2, $3)`,
			id, key, i+1)
		require.NoError(t, err)
	}
	return id
}

func InsertStation(t require.TestingT, db *postgres.DB, name string) int64 {
	var id int64
	err := db.GetContext(context.Background(), &id, `INSERT INTO stations (name) VALUES ($1) RETURNING id`, name)
	require.NoError(t, err)
	return id
}

type Inquiry struct {
	PropertyID uuid.UUID
	LastName   string
	FirstName  string
	Email      string
	Phone      *string
	Body       string
	CreatedAt  time.Time
}

func InsertInquiry(t require.TestingT, db *postgres.DB, q *Inquiry) uuid.UUID {
	var id uuid.UUID
	err := db.GetContext(context.Background(), &id, `
		INSERT INTO inquiries (property_id, last_name, first_name, email, phone, body, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`, q.PropertyID, q.LastName, q.FirstName, q.Email, q.Phone, q.Body, q.CreatedAt)
	require.NoError(t, err)
	return id
}

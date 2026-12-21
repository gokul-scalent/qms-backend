package repo

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type UserRepoImpl struct {
	readDB *sqlx.DB
}

func NewUserRepoImpl(readDB *sqlx.DB) (*UserRepoImpl, error) {
	return &UserRepoImpl{
		readDB: readDB,
	}, nil
}

func (r *UserRepoImpl) getRoleIDs(user entity.User) []int {
	roleIDs := make([]int, 0, len(user.Role))
	seen := make(map[int]bool)

	for _, role := range user.Role {
		if role.ID > 0 && !seen[role.ID] {
			seen[role.ID] = true
			roleIDs = append(roleIDs, role.ID)
		}
	}

	return roleIDs
}

func (r *UserRepoImpl) assignUserRoles(ctx context.Context, tx *sqlx.Tx, userID int, roleIDs []int) error {
	if userID <= 0 || len(roleIDs) == 0 {
		return errors.New("at least one valid role is required")
	}

	// Validate all selected roles.
	query, args, err := sqlx.In(`
		SELECT COUNT(id)
		FROM roles
		WHERE id IN (?)
		  AND status = 'ACTIVE'
		  AND deleted_at IS NULL
	`, roleIDs)
	if err != nil {
		return err
	}

	var activeRoles int
	if err := tx.GetContext(ctx, &activeRoles, query, args...); err != nil {
		return err
	}

	if activeRoles != len(roleIDs) {
		return sql.ErrNoRows
	}

	// Deactivate roles that are no longer selected.
	deleteQuery, deleteArgs, err := sqlx.In(`
		UPDATE user_roles
		SET deleted_at = NOW()
		WHERE user_id = ?
		  AND deleted_at IS NULL
		  AND role_id NOT IN (?)
	`, userID, roleIDs)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, deleteQuery, deleteArgs...); err != nil {
		return err
	}

	// Insert or restore selected role assignments.
	valuePlaceholders := make([]string, 0, len(roleIDs))
	insertArgs := make([]interface{}, 0, len(roleIDs)*2)

	for _, roleID := range roleIDs {
		valuePlaceholders = append(valuePlaceholders, "(?, ?)")
		insertArgs = append(insertArgs, userID, roleID)
	}

	insertQuery := `
		INSERT INTO user_roles (user_id, role_id)
		VALUES ` + strings.Join(valuePlaceholders, ", ") + `
		ON DUPLICATE KEY UPDATE
			deleted_at = NULL
	`

	_, err = tx.ExecContext(ctx, insertQuery, insertArgs...)
	return err
}

func (r *UserRepoImpl) CreateUser(ctx context.Context, user entity.User) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: CreateUser started", reqID)

	tx, err := r.readDB.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("failed to start transaction: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO users (
			first_name, last_name, mobile, email, password, is_password_set,
			profile_image_path, gender, status, last_login_at, session_token,
			created_by_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			first_name = IF(deleted_at IS NOT NULL, VALUES(first_name), first_name),
			last_name = IF(deleted_at IS NOT NULL, VALUES(last_name), last_name),
			mobile = IF(deleted_at IS NOT NULL, VALUES(mobile), mobile),
			password = IF(deleted_at IS NOT NULL, VALUES(password), password),
			is_password_set = IF(deleted_at IS NOT NULL, VALUES(is_password_set), is_password_set),
			profile_image_path = IF(deleted_at IS NOT NULL, VALUES(profile_image_path), profile_image_path),
			gender = IF(deleted_at IS NOT NULL, VALUES(gender), gender),
			status = IF(deleted_at IS NOT NULL, VALUES(status), status),
			last_login_at = IF(deleted_at IS NOT NULL, VALUES(last_login_at), last_login_at),
			session_token = IF(deleted_at IS NOT NULL, VALUES(session_token), session_token),
			created_by_id = IF(deleted_at IS NOT NULL, VALUES(created_by_id), created_by_id),
			deleted_at = IF(deleted_at IS NOT NULL, NULL, deleted_at)
	`

	result, err := tx.ExecContext(ctx, query,
		user.FirstName,
		user.LastName,
		user.Mobile,
		user.Email,
		user.Password,
		user.IsPasswordSet,
		user.ProfileImagePath,
		user.Gender,
		user.Status,
		user.LastLoginAt,
		user.SessionToken,
		user.CreatedByID,
	)
	if err != nil {
		log.Error("failed to create user: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Error("failed to get affected rows: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if rowsAffected == 0 {
		log.Error("User already exists", reqID)
		return 0, errors.ResponseBadRequestError("User already exists")
	}

	// Get user ID (works for both new and restored users).
	var userID int
	err = tx.GetContext(ctx, &userID, `
		SELECT id
		FROM users
		WHERE email = ?
		  AND deleted_at IS NULL
		LIMIT 1
	`, user.Email)
	if err != nil {
		log.Error("failed to get user id: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// Assign or restore user roles.
	roleIDs := r.getRoleIDs(user)

	if len(roleIDs) == 0 {
		return 0, errors.ResponseBadRequestError("At least one role is required")
	}

	if err := r.assignUserRoles(ctx, tx, userID, roleIDs); err != nil {
		log.Error("failed to assign user roles: "+err.Error(), reqID)

		if err == sql.ErrNoRows {
			return 0, errors.ResponseBadRequestError("Invalid or inactive role")
		}

		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err = tx.Commit(); err != nil {
		log.Error("failed to commit create user transaction: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>user: CreateUser completed & user id is "+strconv.Itoa(userID), reqID)
	return userID, nil
}

func (r *UserRepoImpl) PartialUpdateUser(ctx context.Context, user entity.User) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: PartialUpdateUser started for user id "+strconv.Itoa(user.ID), reqID)

	tx, err := r.readDB.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("failed to start transaction: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	columns := []string{}
	args := []interface{}{}

	if user.CreatedByID != 0 {
		columns = append(columns, "created_by_id=?")
		args = append(args, user.CreatedByID)
	}
	if user.Email != "" {
		columns = append(columns, "email=?")
		args = append(args, user.Email)
	}
	if user.FirstName != "" {
		columns = append(columns, "first_name=?")
		args = append(args, user.FirstName)
	}
	if user.Gender != "" {
		columns = append(columns, "gender=?")
		args = append(args, user.Gender)
	}
	if user.IsPasswordSet != "" {
		columns = append(columns, "is_password_set=?")
		args = append(args, user.IsPasswordSet)
	}
	if user.LastName != "" {
		columns = append(columns, "last_name=?")
		args = append(args, user.LastName)
	}
	if user.Mobile != "" {
		columns = append(columns, "mobile=?")
		args = append(args, user.Mobile)
	}
	if user.Password != "" {
		columns = append(columns, "password=?")
		args = append(args, user.Password)
	}
	if user.ProfileImagePath != "" {
		columns = append(columns, "profile_image_path=?")
		args = append(args, user.ProfileImagePath)
	}
	if user.SessionToken != "" {
		columns = append(columns, "session_token=?")
		args = append(args, user.SessionToken)
	}
	if user.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, user.Status)
	}

	if len(columns) > 0 {
		args = append(args, user.ID)

		query := "UPDATE users SET " + strings.Join(columns, ", ") +
			" WHERE id=? AND deleted_at IS NULL"

		_, err = tx.ExecContext(ctx, query, args...)
		if err != nil {
			log.Error("failed to update user: "+err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	if len(user.Role) > 0 {
		roleIDs := r.getRoleIDs(user)

		err = r.assignUserRoles(ctx, tx, user.ID, roleIDs)
		if err != nil {
			log.Error("failed to update user roles: "+err.Error(), reqID)

			if err == sql.ErrNoRows {
				return errors.ResponseBadRequestError("Invalid or inactive role")
			}

			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	if err = tx.Commit(); err != nil {
		log.Error("failed to commit partial update transaction: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>user: PartialUpdateUser completed for user id "+strconv.Itoa(user.ID), reqID)
	return nil
}

func (r *UserRepoImpl) UpdateUser(ctx context.Context, user entity.User) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: UpdateUser started for user id "+strconv.Itoa(user.ID), reqID)

	tx, err := r.readDB.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("failed to start transaction: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	query := `UPDATE users SET
		first_name=?, last_name=?, mobile=?, email=?, password=?,
		is_password_set=?, profile_image_path=?, gender=?, status=?,
		last_login_at=?, session_token=?, created_by_id=?
		WHERE id=? AND deleted_at IS NULL`

	_, err = tx.ExecContext(ctx, query,
		user.FirstName, user.LastName, user.Mobile, user.Email,
		user.Password, user.IsPasswordSet, user.ProfileImagePath,
		user.Gender, user.Status, user.LastLoginAt,
		user.SessionToken, user.CreatedByID, user.ID,
	)
	if err != nil {
		log.Error("failed to update user: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	roleIDs := r.getRoleIDs(user)

	if len(roleIDs) == 0 {
		return errors.ResponseBadRequestError("At least one role is required")
	}

	err = r.assignUserRoles(ctx, tx, user.ID, roleIDs)
	if err != nil {
		log.Error("failed to update user roles: "+err.Error(), reqID)

		if err == sql.ErrNoRows {
			return errors.ResponseBadRequestError("Invalid or inactive role")
		}

		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err = tx.Commit(); err != nil {
		log.Error("failed to commit update user transaction: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>user: UpdateUser completed for user id "+strconv.Itoa(user.ID), reqID)
	return nil
}

func (r *UserRepoImpl) DeleteUser(ctx context.Context, userID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)

	tx, err := r.readDB.BeginTxx(ctx, nil)
	if err != nil {
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	now := time.Now()

	_, err = tx.ExecContext(ctx, ` UPDATE users SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL `, now, userID)
	if err != nil {
		log.Error("failed to delete user: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	_, err = tx.ExecContext(ctx, ` UPDATE user_roles SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL `, now, userID)
	if err != nil {
		log.Error("failed to delete user roles: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err := tx.Commit(); err != nil {
		log.Error("failed to commit delete transaction: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	return nil
}

type userRoleRow struct {
	UserID     int    `db:"user_id"`
	RoleID     int    `db:"role_id"`
	RoleName   string `db:"role_name"`
	RoleCode   string `db:"role_code"`
	RoleStatus string `db:"role_status"`
}

func (r *UserRepoImpl) getRolesByUserIDs(ctx context.Context, userIDs []int) (map[int][]entity.Role, error) {
	roleMap := make(map[int][]entity.Role, len(userIDs))

	if len(userIDs) == 0 {
		return roleMap, nil
	}

	query, args, err := sqlx.In(`
		SELECT
			ur.user_id,
			r.id AS role_id,
			r.name AS role_name,
			r.code AS role_code,
			r.status AS role_status
		FROM user_roles ur
		INNER JOIN roles r
			ON r.id = ur.role_id
			AND r.deleted_at IS NULL
		WHERE ur.deleted_at IS NULL
		  AND ur.user_id IN (?)
		ORDER BY ur.id ASC
	`, userIDs)

	if err != nil {
		return nil, err
	}

	query = r.readDB.Rebind(query)

	rows := []userRoleRow{}

	if err := r.readDB.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		roleMap[row.UserID] = append(roleMap[row.UserID], entity.Role{
			ID:     row.RoleID,
			Name:   row.RoleName,
			Code:   row.RoleCode,
			Status: row.RoleStatus,
		})
	}

	return roleMap, nil
}

func (r *UserRepoImpl) GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: GetUserbyID started for user id "+strconv.Itoa(userID), reqID)

	query := `
		SELECT
			users.*,
			CONCAT_WS(' ', creator.first_name, creator.last_name) AS created_by,
		FROM users
		LEFT JOIN users creator ON users.created_by_id = creator.id
		WHERE users.id = ?
		AND users.deleted_at IS NULL
	`

	userModel := model.User{}
	userEntity := entity.User{}

	err := r.readDB.GetContext(ctx, &userModel, query, userID)
	if err != nil {
		log.Error("core>repo>user: failed to fetch user: "+err.Error(), reqID)
		return userEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	userEntity = converter.UserModelToUserEntity(userModel)
	userEntity.CreatedBy = userModel.CreatedBy.String

	roleMap, err := r.getRolesByUserIDs(ctx, []int{userEntity.ID})
	if err != nil {
		log.Error("failed to fetch user roles: "+err.Error(), reqID)
		return entity.User{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	userEntity.Role = roleMap[userEntity.ID]

	log.Info("core>repo>user: GetUserbyID completed for user id "+strconv.Itoa(userID), reqID)
	return userEntity, nil
}

func (r *UserRepoImpl) ListUser(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.User, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: ListUser started", reqID)

	modelmap := model.UserModelMap

	// Join roles only for filtering.
	// DISTINCT prevents duplicate users when a user has multiple roles.
	fromQuery := `
		FROM users
		LEFT JOIN users creator
			ON users.created_by_id = creator.id
		LEFT JOIN user_roles ur
			ON ur.user_id = users.id
			AND ur.deleted_at IS NULL
		LEFT JOIN roles r
			ON r.id = ur.role_id
			AND r.deleted_at IS NULL
	`

	// 1. Get total user count (without filters).
	totalRecordQuery := `
		SELECT COUNT(DISTINCT users.id)
	` + fromQuery + `
		WHERE users.deleted_at IS NULL
	`

	var totalRecords int

	err := r.readDB.GetContext(ctx, &totalRecords, totalRecordQuery)
	if err != nil {
		log.Error("failed to fetch total user count: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// 2. Apply filters.
	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	whereString := ""
	if len(whereStr) > 0 {
		whereString = " AND " + strings.Join(whereStr, " AND ")
	}

	// 3. Get filtered user count.
	// COUNT(DISTINCT) avoids counting the same user multiple times.
	filteredCountQuery := `
		SELECT COUNT(DISTINCT users.id)
	` + fromQuery + `
		WHERE users.deleted_at IS NULL
	` + whereString

	var totalFilteredRecords int

	err = r.readDB.GetContext(ctx, &totalFilteredRecords, filteredCountQuery, args...)
	if err != nil {
		log.Error("failed to fetch filtered user count: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// 4. Apply pagination and sorting.
	if filter.Page <= 0 {
		filter.Page = 1
	}

	offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)

	sortStr := filterPkg.CreateSortStr(filter.SortOption, modelmap)
	if sortStr == "" {
		sortStr = " ORDER BY users.id DESC "
	}

	// DISTINCT ensures one row per user even if multiple roles exist.
	userListQuery := `
		SELECT DISTINCT
			users.*,
			CONCAT_WS(
				' ',
				creator.first_name,
				creator.last_name
			) AS created_by
	` + fromQuery + `
		WHERE users.deleted_at IS NULL
	` + whereString + `
	` + sortStr + `
		LIMIT ?, ?
	`

	queryArgs := append([]interface{}{}, args...)
	queryArgs = append(queryArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)

	usersModel := []model.User{}

	err = r.readDB.SelectContext(ctx, &usersModel, userListQuery, queryArgs...)
	if err != nil {
		log.Error("failed to fetch users: "+err.Error(), reqID)
		return 0, 0, nil,
			errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// 5. Convert user models into entities.
	userEntities := make([]entity.User, 0, len(usersModel))
	userIDs := make([]int, 0, len(usersModel))

	for _, userModel := range usersModel {
		userEntity := converter.UserModelToUserEntity(userModel)
		userEntity.CreatedBy = userModel.CreatedBy.String

		userEntities = append(userEntities, userEntity)
		userIDs = append(userIDs, userEntity.ID)
	}

	// 6. Fetch all roles for the users on the current page.
	roleMap, err := r.getRolesByUserIDs(ctx, userIDs)
	if err != nil {
		log.Error("failed to fetch user roles: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// 7. Attach multiple roles to their respective users.
	for i := range userEntities {
		userEntities[i].Role = roleMap[userEntities[i].ID]

		if userEntities[i].Role == nil {
			userEntities[i].Role = []entity.Role{}
		}
	}

	log.Info("core>repo>user: ListUser completed", reqID)
	return totalRecords, totalFilteredRecords, userEntities, nil
}

func (r *UserRepoImpl) GetUserDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.User, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: GetUserDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	userModel := model.User{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.readDB.Get(&userModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	userEntity := converter.UserModelToUserEntity(userModel)

	log.Info("core>repo>user: GetUserDetails completed", reqID)
	return &userEntity, nil
}

func (r *UserRepoImpl) IsEmailExists(ctx context.Context, email string) (bool, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: IsEmailExists started", reqID)

	var count int
	query := "SELECT COUNT(id) FROM users WHERE email=? AND deleted_at IS NULL"
	err := r.readDB.GetContext(ctx, &count, query, email)
	if err != nil {
		log.Error(err.Error(), reqID)
		return false, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>user: IsEmailExists completed", reqID)
	return count > 0, nil
}

func (r *UserRepoImpl) GetUserDetailsForLogin(ctx context.Context, email string) (*entity.User, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: GetUserDetailsForLogin started", reqID)

	type loginModel struct {
		ID        int    `db:"id"`
		FirstName string `db:"first_name"`
		LastName  string `db:"last_name"`
		Password  string `db:"password"`
		RoleID    int    `db:"role_id"`
		RoleName  string `db:"role_name"`
		RoleCode  string `db:"role_code"`
	}

	query := `
		SELECT
			users.id,
			users.first_name,
			COALESCE(users.last_name, '') AS last_name,
			COALESCE(users.password, '') AS password,
			roles.id AS role_id,
			roles.name AS role_name,
			roles.code AS role_code
		FROM users
		INNER JOIN user_roles
			ON user_roles.user_id = users.id
			AND user_roles.deleted_at IS NULL
		INNER JOIN roles
			ON roles.id = user_roles.role_id
			AND roles.deleted_at IS NULL
			AND roles.status = 'ACTIVE'
		WHERE
			users.email = ?
			AND users.status = 'ACTIVE'
			AND users.deleted_at IS NULL
		ORDER BY user_roles.id
	`

	userModels := []loginModel{}

	err := r.readDB.SelectContext(ctx, &userModels, query, email)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if len(userModels) == 0 {
		return nil, errors.ResponseNotFoundError(
			"The corresponding user is not found",
		)
	}

	userEntity := entity.User{
		ID:        userModels[0].ID,
		FirstName: userModels[0].FirstName,
		LastName:  userModels[0].LastName,
		Password:  userModels[0].Password,
		Email:     email,
		Role:      make([]entity.Role, 0, len(userModels)),
	}

	for _, role := range userModels {
		userEntity.Role = append(userEntity.Role, entity.Role{
			ID:   role.RoleID,
			Name: role.RoleName,
			Code: role.RoleCode,
		})
	}

	log.Info("core>repo>user: GetUserDetailsForLogin completed", reqID)
	return &userEntity, nil
}

func (r *UserRepoImpl) ImportUsers(ctx context.Context, users []entity.User, loggedInUserID int) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: ImportUsers started", reqID)

	tx, err := r.readDB.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("failed to start transaction: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(
			errors.INTERNAL_SERVER_ERROR,
		)
	}

	defer tx.Rollback()

	successCount := 0

	for index := range users {
		user := &users[index]
		rowNum := index + 2

		rowInfo := "Row " + strconv.Itoa(rowNum) + ": "

		// check email already exists
		var existingUser struct {
			ID        int          `db:"id"`
			DeletedAt sql.NullTime `db:"deleted_at"`
		}

		err := tx.GetContext(
			ctx,
			&existingUser,
			`
            SELECT id, deleted_at
            FROM users
            WHERE LOWER(email) = LOWER(?)
            LIMIT 1
            `,
			user.Email,
		)

		userID := 0

		if err == nil {

			// Do not import an already active user.
			if !existingUser.DeletedAt.Valid {
				return successCount, errors.ResponseBadRequestError(rowInfo + "User with email '" + user.Email + "' already exists")
			}

			// Restore previously deleted user.
			userID = existingUser.ID

			_, err = tx.ExecContext(
				ctx,
				`
                UPDATE users
                SET
                    first_name = ?,
                    last_name = ?,
                    mobile = ?,
                    password = '',
                    is_password_set = 'NO',
                    status = 'ACTIVE',
                    created_by_id = ?,
                    deleted_at = NULL,
                    updated_at = NOW()
                WHERE id = ?
                `,
				user.FirstName,
				user.LastName,
				user.Mobile,
				loggedInUserID,
				userID,
			)

			if err != nil {
				log.Error("failed to restore user: "+err.Error(), reqID)
				return successCount, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			}

			// Clear old plant-role assignments before restoring
			// the assignments supplied in the new CSV.
			_, err = tx.ExecContext(
				ctx,
				`
                UPDATE user_plant_roles
                SET deleted_at = NOW()
                WHERE user_id = ?
                  AND deleted_at IS NULL
                `,
				userID,
			)

			if err != nil {
				log.Error("failed to clear old plant-role assignments: "+err.Error(), reqID)
				return successCount, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			}

		} else if err == sql.ErrNoRows {

			// insert new user

			result, insertErr := tx.ExecContext(
				ctx,
				`
                INSERT INTO users (
                    first_name,
                    last_name,
                    mobile,
                    email,
                    password,
                    is_password_set,
                    status,
                    created_by_id,
                    created_at,
                    updated_at
                )
                VALUES (
                    ?, ?, ?, ?, '', 'NO', 'ACTIVE', ?, NOW(), NOW()
                )
                `,
				user.FirstName,
				user.LastName,
				user.Mobile,
				user.Email,
				loggedInUserID,
			)

			if insertErr != nil {
				log.Error("failed to insert user: "+insertErr.Error(), reqID)
				return successCount, errors.ResponseBadRequestError(rowInfo + "Failed to create user '" + user.Email + "'")
			}

			userID64, insertErr := result.LastInsertId()
			if insertErr != nil {
				log.Error(insertErr.Error(), reqID)
				return successCount, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			}

			userID = int(userID64)

		} else {

			log.Error("failed to check existing user: "+err.Error(), reqID)
			return successCount, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}

		// Resolve and validate plant-role combinations.

		for assignmentIndex := range user.PlantRoles {

			assignment := &user.PlantRoles[assignmentIndex]

			// Resolve Plant ID.
			err = tx.GetContext(
				ctx,
				&assignment.PlantID,
				`
                SELECT id
                FROM plants
                WHERE UPPER(TRIM(plant_code)) = UPPER(TRIM(?))
                  AND status = 'ACTIVE'
                  AND deleted_at IS NULL
                LIMIT 1
                `,
				assignment.PlantCode,
			)

			if err != nil {
				if err == sql.ErrNoRows {
					return successCount, errors.ResponseBadRequestError(rowInfo + "Plant '" + assignment.PlantCode + "' not found or inactive")
				}
				log.Error("failed to resolve plant: "+err.Error(), reqID)
				return successCount, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			}

			// Resolve Role ID.
			err = tx.GetContext(
				ctx,
				&assignment.RoleID,
				`
                SELECT id
                FROM roles
                WHERE UPPER(TRIM(code)) = UPPER(TRIM(?))
                  AND status = 'ACTIVE'
                  AND deleted_at IS NULL
                LIMIT 1
                `,
				assignment.RoleCode,
			)

			if err != nil {
				if err == sql.ErrNoRows {
					return successCount, errors.ResponseBadRequestError(rowInfo + "Role '" + assignment.RoleCode + "' not found or inactive")
				}
				log.Error("failed to resolve role: "+err.Error(), reqID)
				return successCount, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			}

			// Insert user-plant-role mapping.

			_, err = tx.ExecContext(
				ctx,
				`
                INSERT INTO user_plant_roles (
                    user_id,
                    plant_id,
                    role_id,
                    created_at,
                    updated_at
                )
                VALUES (?, ?, ?, NOW(), NOW())
                ON DUPLICATE KEY UPDATE
                    deleted_at = NULL,
                    updated_at = NOW()
                `,
				userID,
				assignment.PlantID,
				assignment.RoleID,
			)

			if err != nil {
				log.Error("failed to assign plant-role to user: "+err.Error(), reqID)
				return successCount, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			}
		}

		successCount++
	}

	if err := tx.Commit(); err != nil {
		log.Error("failed to commit user import transaction: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>user: ImportUsers completed. Count: "+strconv.Itoa(successCount), reqID)
	return successCount, nil
}

package chapter6

//go:generate mockgen -source=$GOFILE -destination=kadai_mock.go -package=$GOPACKAGE -self_package=github.com/apbgo/go-study-group/$GOPACKAGE

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const (
	// 同時に付与された場合に加算が失われないよう、FOR UPDATEで行ロックを取る
	// IN句の ? は、itemIDsの数に合わせて組み立てるため、末尾の「)」はコード側で付ける
	queryFindByUserIdAndItemIDs = "SELECT user_id, item_id, count, created_at, updated_at, deleted_at" +
		" FROM i_user_item" +
		" WHERE user_id = ? AND deleted_at IS NULL AND item_id IN ("
	queryFindForUpdate = " FOR UPDATE"

	queryInsert = "INSERT INTO i_user_item (user_id, item_id, count, created_at, updated_at) VALUES (?, ?, ?, ?, ?)"
	queryUpdate = "UPDATE i_user_item SET count = ?, updated_at = ? WHERE user_id = ? AND item_id = ? AND deleted_at IS NULL"
)

// [課題内容]
// 以下の2つのInterface(IFUserItemService, IFUserItemRepository)を満たすstructを実装してください。
// 今回の課題ではトランザクション境界はProvide()内で構いません。
// gomockを利用してRepositoryのMockファイルを自動生成しています。
// テストではIFUserItemRepositoryをモックしたUserItemServiceを使ってみましょう。
// TransactionのBegin, Commit, Rollbackも本来Mockしたいですが、実装が多くなってしまうので
// 今回はする必要がありません。

// Reward 報酬モデル
type Reward struct {
	ItemID int64
	Count  int64
}

// IFUserItemService 報酬の付与の機能を表すインターフェイス
type IFUserItemService interface {
	// 対象のUserIDに引数で渡された報酬を付与します.
	Provide(ctx context.Context, userID int64, rewards ...Reward) error
}

// IFUserItemRepository i_user_itemテーブルへの操作を行うインターフェイス
type IFUserItemRepository interface {
	// FindByUserIdAndItemIDs 一致するモデルを複数返却する.
	FindByUserIdAndItemIDs(
		ctx context.Context,
		tx *sql.Tx,
		userID int64,
		itemIDs []int64,
	) (iUserItems []*IUserItem, err error)

	// Insert 対象のモデルから1件Insertを実行する
	Insert(
		ctx context.Context,
		tx *sql.Tx,
		iUserItem *IUserItem,
	) error

	// Update対象のモデルから1件Updateを実行する
	// Update対象レコードが0件の場合、okはfalseになる
	Update(
		ctx context.Context,
		tx *sql.Tx,
		iUserItem *IUserItem,
	) (ok bool, err error)
}

// UserItemService [実装対象]
type UserItemService struct {
	db                 *sql.DB
	userItemRepository IFUserItemRepository
}

// NewUserItemService コンストラクタ [実装対象]
func NewUserItemService(
	db *sql.DB,
	userItemRepository *UserItemRepository,
) *UserItemService {
	return &UserItemService{
		db:                 db,
		userItemRepository: userItemRepository,
	}
}

// Provide 対象のUserIDに引数で渡された報酬を付与します.
// 所持していないアイテムはInsert、所持しているアイテムは所持数を加算してUpdateします.
// トランザクション境界はこの関数内です.
func (s *UserItemService) Provide(ctx context.Context, userID int64, rewards ...Reward) error {
	if len(rewards) == 0 {
		return nil
	}

	// 同じItemIDが複数渡された場合は合算する (順序は渡された順を維持する)
	itemIDs := make([]int64, 0, len(rewards))
	counts := make(map[int64]int64, len(rewards))
	for _, r := range rewards {
		if r.Count <= 0 {
			return fmt.Errorf("invalid reward count: itemID=%d, count=%d", r.ItemID, r.Count)
		}
		if _, ok := counts[r.ItemID]; !ok {
			itemIDs = append(itemIDs, r.ItemID)
		}
		counts[r.ItemID] += r.Count
	}

	// Transactionを開始
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return err
	}
	// 通常はCommit()。Commit前にreturnした場合はRollbackされる (Commit後に呼ばれても無害)
	defer tx.Rollback()

	// 既に所持しているアイテムを1回のクエリでまとめて取得する
	iUserItems, err := s.userItemRepository.FindByUserIdAndItemIDs(ctx, tx, userID, itemIDs)
	if err != nil {
		return err
	}
	owned := make(map[int64]*IUserItem, len(iUserItems))
	for _, iUserItem := range iUserItems {
		owned[iUserItem.ItemID] = iUserItem
	}

	for _, itemID := range itemIDs {
		// 所持済み: 所持数を加算してUpdate
		if iUserItem, ok := owned[itemID]; ok {
			iUserItem.Count += counts[itemID]
			updated, err := s.userItemRepository.Update(ctx, tx, iUserItem)
			if err != nil {
				return err
			}
			if !updated {
				return fmt.Errorf("failed to update: userID=%d, itemID=%d", userID, itemID)
			}
			continue
		}

		// 未所持: Insert
		if err := s.userItemRepository.Insert(ctx, tx, &IUserItem{
			UserID: userID,
			ItemID: itemID,
			Count:  counts[itemID],
		}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// UserItemRepository [実装対象]
type UserItemRepository struct {
}

// NewUserItemRepository コンストラクタ [実装対象]
func NewUserItemRepository() *UserItemRepository {
	return &UserItemRepository{}
}

// FindByUserIdAndItemIDs 一致するモデルを複数返却する.
func (r *UserItemRepository) FindByUserIdAndItemIDs(
	ctx context.Context,
	tx *sql.Tx,
	userID int64,
	itemIDs []int64,
) ([]*IUserItem, error) {
	// IN () はSQLエラーになるため、先に空で返す
	if len(itemIDs) == 0 {
		return nil, nil
	}

	// IN (?, ?, ...) をitemIDsの数だけ作る。値はSQLに結合せず、引数で渡す (SQLインジェクション対策)
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(itemIDs)), ", ")
	query := queryFindByUserIdAndItemIDs + placeholders + ")" + queryFindForUpdate

	args := make([]interface{}, 0, len(itemIDs)+1)
	args = append(args, userID)
	for _, itemID := range itemIDs {
		args = append(args, itemID)
	}

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*IUserItem

	// 1レコードずつ、処理する
	for rows.Next() {
		// モデルを作成して、カラムへのポインタをScan()に渡す
		record := &IUserItem{}
		if err = rows.Scan(
			&record.UserID,
			&record.ItemID,
			&record.Count,
			&record.CreatedAt,
			&record.UpdatedAt,
			&record.DeletedAt,
		); err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	// 処理中にエラーが発生する場合もあるのでここの処理を忘れずに
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

// Insert 対象のモデルから1件Insertを実行する
func (r *UserItemRepository) Insert(
	ctx context.Context,
	tx *sql.Tx,
	iUserItem *IUserItem,
) error {
	now := time.Now()

	// UPDATE, INSERT, DELETEなどはExecを利用する
	_, err := tx.ExecContext(
		ctx,
		queryInsert,
		iUserItem.UserID,
		iUserItem.ItemID,
		iUserItem.Count,
		now,
		now,
	)
	return err
}

// Update 対象のモデルから1件Updateを実行する
// Update対象レコードが0件の場合、okはfalseになる
func (r *UserItemRepository) Update(
	ctx context.Context,
	tx *sql.Tx,
	iUserItem *IUserItem,
) (ok bool, err error) {
	result, err := tx.ExecContext(
		ctx,
		queryUpdate,
		iUserItem.Count,
		time.Now(),
		iUserItem.UserID,
		iUserItem.ItemID,
	)
	if err != nil {
		return false, err
	}

	// 更新したレコード数を受け取ることが可能
	// (MySQLは「値が変わった行数」だが、updated_atも更新するため、対象があれば1になる)
	count, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

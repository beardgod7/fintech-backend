# Race Condition Prevention in Account Creation

## Problem Statement

When multiple account creation requests are sent simultaneously for the same user and account type, a race condition can occur where both requests pass the duplicate check before either completes, resulting in duplicate accounts.

### Example Scenario
```
Time    Request A                           Request B
----    ---------                           ---------
T1      Check: User has savings? → No
T2                                          Check: User has savings? → No
T3      Create savings account
T4                                          Create savings account
Result: User now has 2 savings accounts (BUG!)
```

## Solution Implementation

We implemented a **three-layer defense strategy** to prevent race conditions:

### 1. Database Unique Constraint (Primary Defense)

**What it does:** Enforces uniqueness at the database level, making it impossible to insert duplicate (user_id, account_type) combinations.

**Implementation:**
```go
type Account struct {
    UserID      uuid.UUID   `gorm:"type:uuid;not null;index:idx_user_account_type"`
    AccountType AccountType `gorm:"type:varchar(20);not null;index:idx_user_account_type"`
    Version     int         `gorm:"default:0;not null"`
    // ... other fields
}

func (Account) Indexes() []gorm.Index {
    return []gorm.Index{
        {
            Name:    "idx_user_account_type",
            Fields:  []string{"user_id", "account_type"},
            Unique:  true,
            Comment: "Prevent duplicate account types per user",
        },
    }
}
```

**How it works:**
- Database creates a unique index on (user_id, account_type)
- Any attempt to insert a duplicate will fail at the database level
- This is the most reliable protection as it's enforced by PostgreSQL itself

**Benefits:**
- Works even if application logic fails
- Protects against bugs in code
- Atomic operation at database level
- No race condition possible

### 2. Database-Level Locking (SELECT FOR UPDATE)

**What it does:** Locks rows during the check operation, preventing other transactions from reading the same data until the first transaction completes.

**Implementation:**
```go
func (r *repository) UserHasAccountType(tx *gorm.DB, userID uuid.UUID, accountType AccountType) (bool, error) {
    var count int64
    err := tx.Model(&Account{}).
        Where("user_id = ? AND account_type = ?", userID, accountType).
        Clauses(clause.Locking{Strength: "UPDATE"}).
        Count(&count).Error
    return count > 0, err
}
```

**How it works:**
```
Time    Request A                                   Request B
----    ---------                                   ---------
T1      BEGIN TRANSACTION
T2      SELECT ... FOR UPDATE (acquires lock)
T3                                                  BEGIN TRANSACTION
T4                                                  SELECT ... FOR UPDATE (WAITS for lock)
T5      Check passes, create account
T6      COMMIT (releases lock)
T7                                                  Lock acquired, check fails
T8                                                  Returns error
```

**Benefits:**
- Prevents concurrent checks
- Forces sequential processing
- Works within transaction boundaries

**Trade-offs:**
- Slight performance impact (requests wait for locks)
- Only works if all code uses transactions properly

### 3. Optimistic Locking with Version Numbers

**What it does:** Adds a version field that increments on every update, detecting if data changed between read and write.

**Implementation:**
```go
type Account struct {
    Version int `gorm:"default:0;not null"`
    // ... other fields
}
```

**How it works:**
- Each account has a version number (starts at 0)
- When updating, check if version matches expected value
- If version changed, someone else modified the record
- Useful for future account updates (balance changes, etc.)

**Example:**
```go
// Read account with version 5
account := GetAccount(id) // version = 5

// Try to update
result := db.Model(&Account{}).
    Where("id = ? AND version = ?", account.ID, account.Version).
    Updates(map[string]interface{}{
        "balance": newBalance,
        "version": account.Version + 1,
    })

if result.RowsAffected == 0 {
    return errors.New("account was modified by another transaction")
}
```

**Benefits:**
- No locks needed
- Better performance for high-concurrency scenarios
- Detects conflicts after they happen

**Trade-offs:**
- Requires retry logic
- More complex error handling

## Error Handling

We added intelligent error parsing to provide user-friendly messages:

```go
func parseDBError(err error) error {
    if err == nil {
        return nil
    }
    
    errMsg := err.Error()
    if contains(errMsg, "duplicate") || contains(errMsg, "unique") || 
       contains(errMsg, "idx_user_account_type") {
        return errors.New("you already have an account of this type")
    }
    
    return err
}
```

**What it does:**
- Catches database unique constraint violations
- Returns user-friendly error message
- Hides technical database errors from users

## Testing the Implementation

### Test Case 1: Sequential Requests (Should Work)
```bash
# Request 1
curl -X POST http://localhost:8080/account \
  -H "Authorization: Bearer <token>" \
  -d '{"account_type": "savings"}'
# Response: 201 Created

# Request 2 (different type)
curl -X POST http://localhost:8080/account \
  -H "Authorization: Bearer <token>" \
  -d '{"account_type": "current"}'
# Response: 201 Created
```

### Test Case 2: Duplicate Type (Should Fail)
```bash
# Request 1
curl -X POST http://localhost:8080/account \
  -H "Authorization: Bearer <token>" \
  -d '{"account_type": "savings"}'
# Response: 201 Created

# Request 2 (same type)
curl -X POST http://localhost:8080/account \
  -H "Authorization: Bearer <token>" \
  -d '{"account_type": "savings"}'
# Response: 400 Bad Request
# {"error": "you already have an account of this type"}
```

### Test Case 3: Concurrent Requests (Should Fail Gracefully)
```bash
# Send two requests simultaneously
curl -X POST http://localhost:8080/account \
  -H "Authorization: Bearer <token>" \
  -d '{"account_type": "savings"}' &
  
curl -X POST http://localhost:8080/account \
  -H "Authorization: Bearer <token>" \
  -d '{"account_type": "savings"}' &

# Result: One succeeds (201), one fails (400)
```

## Migration Steps

To apply these changes to an existing database:

```sql
-- Add version column
ALTER TABLE accounts ADD COLUMN version INTEGER DEFAULT 0 NOT NULL;

-- Create unique constraint
CREATE UNIQUE INDEX idx_user_account_type ON accounts(user_id, account_type);
```

Or let GORM auto-migrate:
```go
db.AutoMigrate(&account.Account{})
```

## Performance Impact

- **Unique Constraint**: Negligible (index lookup is fast)
- **SELECT FOR UPDATE**: Small impact (adds locking overhead)
- **Version Field**: Negligible (just an integer column)

**Overall**: The performance impact is minimal compared to the data integrity benefits.

## Summary

| Layer | Protection Level | Performance | Complexity |
|-------|-----------------|-------------|------------|
| Unique Constraint | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐ |
| SELECT FOR UPDATE | ⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐ |
| Optimistic Locking | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |

**Recommendation**: The unique constraint is the most important and reliable protection. The other two layers provide additional safety and are useful for different scenarios.

## Future Enhancements

1. Add retry logic for optimistic locking failures
2. Implement distributed locking for multi-server deployments
3. Add monitoring/alerting for race condition attempts
4. Consider using database advisory locks for complex operations

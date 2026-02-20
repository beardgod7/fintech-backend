# Transaction Module Summary

## Features Implemented

### 1. Transaction Types
- **Deposit**: Add funds to account
- **Withdraw**: Remove funds from account (with balance check)
- **Transfer**: Send funds to external account

### 2. Race Condition Prevention
- **Row-level locking** using `SELECT FOR UPDATE`
- Ensures only one transaction modifies account balance at a time
- Prevents lost updates and inconsistent balances

### 3. Idempotency
- Every request requires unique `idempotency_key`
- Duplicate requests return same result without re-processing
- Database unique constraint prevents duplicate transactions
- See `IDEMPOTENCY_IMPLEMENTATION.md` for detailed explanation

### 4. Balance Validation
- Withdraw/Transfer checks for sufficient funds
- Returns "insufficient funds" error if balance too low
- Check performed AFTER row lock for accuracy

### 5. Transaction History
- Complete audit trail of all transactions
- Stores balance before/after each transaction
- Filterable by account or user
- Paginated results

## API Endpoints

### POST /transaction/deposit
```json
{
  "account_id": "uuid",
  "amount": 100.00,
  "narration": "Salary deposit",
  "idempotency_key": "unique-key-123"
}
```

### POST /transaction/withdraw
```json
{
  "account_id": "uuid",
  "amount": 50.00,
  "narration": "ATM withdrawal",
  "idempotency_key": "unique-key-456"
}
```

### POST /transaction/transfer
```json
{
  "account_id": "uuid",
  "amount": 200.00,
  "recipient_name": "John Doe",
  "recipient_account_number": "1234567890",
  "recipient_bank": "Example Bank",
  "narration": "Payment for services",
  "idempotency_key": "unique-key-789"
}
```

### GET /transaction/history
Query params:
- `account_id` (optional): Filter by specific account
- `page` (default: 1): Page number
- `page_size` (default: 20): Results per page

## Database Schema

### transactions table
- `id`: UUID primary key
- `idempotency_key`: Unique constraint (prevents duplicates)
- `user_id`: Owner of transaction
- `account_id`: Account being transacted
- `type`: deposit/withdraw/transfer
- `amount`: Transaction amount
- `balance_before`: Balance before transaction
- `balance_after`: Balance after transaction
- `status`: pending/completed/failed
- `reference`: Unique transaction reference
- `narration`: Transaction description
- `recipient_name`: For transfers
- `recipient_account_number`: For transfers
- `recipient_bank`: For transfers
- `created_at`, `updated_at`: Timestamps

## Security Features

1. **Authentication Required**: All endpoints require JWT token
2. **Authorization**: Users can only transact on their own accounts
3. **Balance Validation**: Prevents overdrafts
4. **Atomic Operations**: All-or-nothing transactions
5. **Audit Trail**: Complete transaction history

## How It Works

### Deposit Flow
1. Validate user owns account
2. Check idempotency key
3. Lock account row
4. Record balance before
5. Add amount to balance
6. Record balance after
7. Create transaction record
8. Update account balance
9. Commit transaction

### Withdraw/Transfer Flow
1. Validate user owns account
2. Check idempotency key
3. Lock account row
4. Check sufficient balance
5. Record balance before
6. Subtract amount from balance
7. Record balance after
8. Create transaction record
9. Update account balance
10. Commit transaction

## Testing

### Test Idempotency
```bash
# Make same request twice with same key
curl -X POST /transaction/deposit \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"account_id":"uuid","amount":100,"idempotency_key":"test-1"}'

# Second request returns same result, balance not doubled
curl -X POST /transaction/deposit \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"account_id":"uuid","amount":100,"idempotency_key":"test-1"}'
```

### Test Insufficient Funds
```bash
# Try to withdraw more than balance
curl -X POST /transaction/withdraw \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"account_id":"uuid","amount":999999,"idempotency_key":"test-2"}'

# Response: {"error": "insufficient funds"}
```

### Test Concurrent Transactions
Run multiple withdrawals simultaneously - only valid ones succeed, balance remains consistent.

## Files Created

1. `internals/modules/transaction/model.go` - Data models
2. `internals/modules/transaction/dto.go` - Request/Response DTOs
3. `internals/modules/transaction/repository.go` - Database operations
4. `internals/modules/transaction/service.go` - Business logic
5. `internals/modules/transaction/handler.go` - HTTP handlers
6. `internals/modules/transaction/account_adapter.go` - Account integration
7. `IDEMPOTENCY_IMPLEMENTATION.md` - Detailed idempotency docs
8. `TRANSACTION_MODULE_SUMMARY.md` - This file

## Key Takeaways

✅ **Idempotency**: Safe retries, no duplicate charges
✅ **Race Condition Prevention**: Row locking ensures consistency
✅ **Balance Validation**: Prevents overdrafts
✅ **Audit Trail**: Complete transaction history
✅ **ACID Compliance**: Database transactions ensure data integrity
✅ **Security**: Authentication and authorization enforced


## Internal Transfers

### How It Works

When you transfer to an account number that exists in the platform:

1. **Sender Side (Debit)**:
   - Deducts amount from sender's balance
   - Creates transfer transaction (shows as debit)
   - Records recipient details

2. **Recipient Side (Credit)**:
   - Adds amount to recipient's balance
   - Creates deposit transaction (shows as credit)
   - Records sender's account number
   - Narration: "Transfer from [sender_account_number]"

3. **Both Transactions**:
   - Appear in respective transaction histories
   - Atomic operation (both succeed or both fail)
   - Same idempotency protection

### Example

**User A transfers $100 to User B (internal account)**

User A's transaction history:
```json
{
  "type": "transfer",
  "amount": 100.00,
  "balance_before": 500.00,
  "balance_after": 400.00,
  "recipient_name": "User B",
  "recipient_account": "5012345678",
  "narration": "Payment for services"
}
```

User B's transaction history:
```json
{
  "type": "deposit",
  "amount": 100.00,
  "balance_before": 200.00,
  "balance_after": 300.00,
  "recipient_account": "5087654321",
  "recipient_bank": "Internal Transfer",
  "narration": "Transfer from 5087654321"
}
```

### External Transfers

If recipient account number doesn't exist in platform:
- Only sender's debit transaction is created
- Funds are deducted but not credited internally
- Treated as external bank transfer

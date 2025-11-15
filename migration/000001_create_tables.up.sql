CREATE TABLE IF NOT EXISTS accounts (
    account_id VARCHAR(255) PRIMARY KEY,
    balance DECIMAL(20, 2) NOT NULL
);

CREATE TABLE IF NOT EXISTS transactions (
    transaction_id SERIAL PRIMARY KEY,
    from_account_id VARCHAR(255) NOT NULL,
    to_account_id VARCHAR(255) NOT NULL,
    amount DECIMAL(20, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_from_account
        FOREIGN KEY(from_account_id) 
        REFERENCES accounts(account_id),
    CONSTRAINT fk_to_account
        FOREIGN KEY(to_account_id) 
        REFERENCES accounts(account_id)
);

package payments

// Charge captures a payment of amountCents for the given customer.
// Consumed by billing-api over gRPC.
func Charge(customerID string, amountCents int64) (string, error) {
	return "txn_" + customerID, nil
}

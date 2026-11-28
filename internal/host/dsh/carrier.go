package dsh

// CarrierDone is the lifetime of this actual bridge process. It is also the
// authority returned by every RemoteStream on the client.
func (c *Client) CarrierDone() <-chan struct{} { return c.done }

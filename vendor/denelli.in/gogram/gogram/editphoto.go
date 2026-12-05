package gogram

import "context"

// EditPhoto replaces the picture and caption of one of the account's own
// messages. src is a file path, []byte or io.Reader.
func (c *Client) EditPhoto(ctx context.Context, peer any, id int, src any, caption string, opts ...SendOption) (*Message, error) {
	data, _, err := readSource(src)
	if err != nil {
		return nil, err
	}
	f, err := c.upload(ctx, data, nil)
	if err != nil {
		return nil, err
	}
	ip, err := c.inputPeer(ctx, peer)
	if err != nil {
		return nil, err
	}
	req := TL("messages.editMessage", "peer", ip, "id", id, "media", photoMedia(f))
	if err := c.applySendOpts(req, peer, caption, opts); err != nil {
		return nil, err
	}
	return c.firstMessage(c.Invoke(ctx, req))
}

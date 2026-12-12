CREATE TABLE posts (
  id         uuid PRIMARY KEY,
  author_id  uuid        NOT NULL REFERENCES users(id),
  text       text        NOT NULL CHECK (char_length(text) BETWEEN 1 AND 280),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX posts_feed_idx ON posts (created_at DESC, id DESC);

CREATE TABLE likes (
  user_id    uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  post_id    uuid        NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, post_id)
);

CREATE INDEX likes_post_idx ON likes (post_id);

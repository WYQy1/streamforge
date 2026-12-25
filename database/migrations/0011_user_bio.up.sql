-- 用户个人简介：非空字符串默认 ''，避免历史用户出现 NULL 三态。
ALTER TABLE users
    ADD COLUMN bio VARCHAR(200) NOT NULL DEFAULT '' AFTER avatar_url;

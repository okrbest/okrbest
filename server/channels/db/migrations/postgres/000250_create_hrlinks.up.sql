-- 외래 키는 README 의 원칙에서 벗어난 예외다. 사용자 행이 어느 경로로 지워지든(봇 삭제, 이 표를 모르는
-- 옛 서버 포함) 로그인용 비밀인 linkkey 가 함께 사라져야 한다. 새 빈 표라 기존 행을 검사하지 않는다.
CREATE TABLE IF NOT EXISTS hrlinks (
    userid   varchar(26) PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    linkkey  varchar(1024) NOT NULL,
    createat bigint NOT NULL,
    updateat bigint NOT NULL
);

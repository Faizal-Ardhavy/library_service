-- Users
INSERT INTO users (id, name, email, password_hash, is_admin) VALUES
    (1, 'Admin', 'admin@ordent.local', '$2a$12$tRKAG/gC60z6PgImcZRN1.XhKYOuA8veXibCj/vr2cKOoi2H73YUK', TRUE),
    (2, 'User One', 'user1@ordent.local', '$2a$12$89r9VOo/EwSrzMy1kMQvFeVg61Z/6wgDSDQN.tCa2wp1Pj3CMbaOC', FALSE),
    (3, 'User Two', 'user2@ordent.local', '$2a$12$stAtKzDJig7LeL.ckmEKe.mEmXiWYtuNoT0FOr9EUKdewxOJd8672', FALSE),
    (4, 'User Three', 'user3@ordent.local', '$2a$12$VmcVb14FQSaCaewQOAIKIugicHkg9GyX6XfFzk8v7eCtssXWXRLfm', FALSE)
-- pw for each users "admin123","user123","user234","user345",

ON DUPLICATE KEY UPDATE
    name=VALUES(name),
    password_hash=VALUES(password_hash),
    is_admin=VALUES(is_admin);

-- Books (created_by = admin id 1)
INSERT INTO books (id, title, author, isbn, stock, created_by) VALUES
    (1, 'Clean Code', 'Robert C. Martin', '978-0132350884', 5, 1),
    (2, 'The Pragmatic Programmer', 'Andrew Hunt', '978-0201616224', 3, 1),
    (3, 'Design Patterns', 'Erich Gamma et al.', '978-0201633610', 4, 1),
    (4, 'Refactoring', 'Martin Fowler', '978-0201485677', 2, 1),
    (5, 'Domain-Driven Design', 'Eric Evans', '978-0321125217', 2, 1),
    (6, 'Building Microservices', 'Sam Newman', '978-1491950357', 3, 1),
    (7, 'The Go Programming Language', 'Alan A. A. Donovan', '978-0134190440', 6, 1),
    (8, 'Go in Action', 'William Kennedy', '978-1617291784', 4, 1),
    (9, 'Introduction to Algorithms', 'Thomas H. Cormen', '978-0262033848', 2, 1),
    (10, 'Clean Architecture', 'Robert C. Martin', '978-0134494166', 3, 1)
ON DUPLICATE KEY UPDATE
    title=VALUES(title),
    author=VALUES(author),
    stock=VALUES(stock),
    created_by=VALUES(created_by);

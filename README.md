```bash
time go test --shuffle on ./...

?    github.com/goropikari/go_db_parallel_test/db [no test files]
ok   github.com/goropikari/go_db_parallel_test/domain1/db 13.603s
ok   github.com/goropikari/go_db_parallel_test/domain2/db 13.476s
?    github.com/goropikari/go_db_parallel_test/model [no test files]
?    github.com/goropikari/go_db_parallel_test/testing/db [no test files]

real 0m14.182s
user 0m1.949s
sys 0m0.886s
```

```bash
time go test -p 1 --shuffle on ./...

?    github.com/goropikari/go_db_parallel_test/db [no test files]
ok   github.com/goropikari/go_db_parallel_test/domain1/db 13.494s
ok   github.com/goropikari/go_db_parallel_test/domain2/db 12.659s
?    github.com/goropikari/go_db_parallel_test/model [no test files]
?    github.com/goropikari/go_db_parallel_test/testing/db [no test files]

real 0m27.694s
user 0m2.163s
sys 0m0.994s
```

```bash
time bash -c 'DISABLE_TEST_CONTAINERS=true go test --shuffle on ./...'

?    github.com/goropikari/go_db_parallel_test/db [no test files]
ok   github.com/goropikari/go_db_parallel_test/domain1/db 0.024s
ok   github.com/goropikari/go_db_parallel_test/domain2/db 0.025s
?    github.com/goropikari/go_db_parallel_test/model [no test files]
?    github.com/goropikari/go_db_parallel_test/testing/db [no test files]

real 0m0.629s
user 0m1.496s
sys 0m0.608s
```

```bash
time bash -c 'DISABLE_GO_TXDB=true go test --shuffle on ./...'

?    github.com/goropikari/go_db_parallel_test/db [no test files]
-test.shuffle 1754903377944052742
--- FAIL: TestUserRepository_Save (0.02s)
    --- FAIL: TestUserRepository_Save/independent_other_subtest (0.00s)
        user_repository_test.go:47:
             Error Trace: /workspaces/go_db_parallel_test/domain1/db/user_repository_test.go:47
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/independent_other_subtest
    --- FAIL: TestUserRepository_Save/dup_email (0.00s)
        user_repository_test.go:65:
             Error Trace: /workspaces/go_db_parallel_test/domain1/db/user_repository_test.go:65
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/dup_email
FAIL
FAIL github.com/goropikari/go_db_parallel_test/domain1/db 13.696s
-test.shuffle 1754903377978464899
--- FAIL: TestUserRepository_Save (0.01s)
    --- FAIL: TestUserRepository_Save/independent_other_subtest (0.00s)
        user_repository_test.go:47:
             Error Trace: /workspaces/go_db_parallel_test/domain2/db/user_repository_test.go:47
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/independent_other_subtest
    --- FAIL: TestUserRepository_Save/dup_email (0.00s)
        user_repository_test.go:65:
             Error Trace: /workspaces/go_db_parallel_test/domain2/db/user_repository_test.go:65
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/dup_email
FAIL
FAIL github.com/goropikari/go_db_parallel_test/domain2/db 13.748s
?    github.com/goropikari/go_db_parallel_test/model [no test files]
?    github.com/goropikari/go_db_parallel_test/testing/db [no test files]
FAIL

real 0m14.360s
user 0m1.941s
sys 0m0.947s
```

```bash
time bash -c 'DISABLE_TEST_CONTAINERS=true go test -p 1 --shuffle on ./...'

?    github.com/goropikari/go_db_parallel_test/db [no test files]
ok   github.com/goropikari/go_db_parallel_test/domain1/db 0.036s
ok   github.com/goropikari/go_db_parallel_test/domain2/db 0.027s
?    github.com/goropikari/go_db_parallel_test/model [no test files]
?    github.com/goropikari/go_db_parallel_test/testing/db [no test files]

real 0m1.562s
user 0m1.635s
sys 0m0.642s
```

```bash
# go-txdb をオフっているから他のサブテストのデータが残っている
time bash -c 'DISABLE_GO_TXDB=true go test -p 1 --shuffle on ./...'

?    github.com/goropikari/go_db_parallel_test/db [no test files]
-test.shuffle 1754903452227180690
--- FAIL: TestUserRepository_Save (0.02s)
    --- FAIL: TestUserRepository_Save/independent_other_subtest (0.00s)
        user_repository_test.go:47:
             Error Trace: /workspaces/go_db_parallel_test/domain1/db/user_repository_test.go:47
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/independent_other_subtest
    --- FAIL: TestUserRepository_Save/dup_email (0.00s)
        user_repository_test.go:65:
             Error Trace: /workspaces/go_db_parallel_test/domain1/db/user_repository_test.go:65
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/dup_email
FAIL
FAIL github.com/goropikari/go_db_parallel_test/domain1/db 13.466s
-test.shuffle 1754903466057728806
--- FAIL: TestUserRepository_Save (0.02s)
    --- FAIL: TestUserRepository_Save/independent_other_subtest (0.00s)
        user_repository_test.go:47:
             Error Trace: /workspaces/go_db_parallel_test/domain2/db/user_repository_test.go:47
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/independent_other_subtest
    --- FAIL: TestUserRepository_Save/dup_email (0.00s)
        user_repository_test.go:65:
             Error Trace: /workspaces/go_db_parallel_test/domain2/db/user_repository_test.go:65
             Error:       Received unexpected error:
                          Error 1062 (23000): Duplicate entry 'foo@example.com' for key 'users.email_unique'
             Test:        TestUserRepository_Save/dup_email
FAIL
FAIL github.com/goropikari/go_db_parallel_test/domain2/db 13.228s
?    github.com/goropikari/go_db_parallel_test/model [no test files]
?    github.com/goropikari/go_db_parallel_test/testing/db [no test files]
FAIL

real 0m28.354s
user 0m2.264s
sys 0m1.059s
```

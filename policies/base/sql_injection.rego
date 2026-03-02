package governor.sql_injection

default allow = true

sql_injection_patterns := [
    "DROP TABLE",
    "TRUNCATE TABLE",
    "DELETE FROM",
    "xp_cmdshell",
]

body := lower(input.request.body)

deny[msg] {
    pattern := sql_injection_patterns[_]
    contains(body, lower(pattern))
    msg := sprintf("SQL injection pattern detected: %s", [pattern])
}

deny[msg] {
    contains(body, "delete from")
    contains(body, "where 1=1")
    msg := "SQL injection pattern detected: DELETE FROM ... WHERE 1=1"
}

allow = false {
    count(deny) > 0
}

violations := deny

import os

def dangerous_code():
    try:
        user_input = "print('hello')"
        eval(user_input) # PY002
    except: # PY001
        pass

def sql_injection(user_id):
    query = "SELECT * FROM users WHERE id = " + user_id # PY004
    return query

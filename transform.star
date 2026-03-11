# THIS IS SO COOL WHATTTTTTTT ARE YOU KIDDING

def transform(raw):
    record = json.decode(raw)
    user   = record["user"]
    order  = record["order"]
    meta   = record["metadata"]

    output = {
        "full_name":   user["first_name"] + " " + user["last_name"],
        "email":       user["email"],
        "age":         user["age"],
        "order_id":    order["id"],
        "order_total": order["total"],
        "item_count":  len(order["items"]),
        "items":       order["items"],
        "source":      meta["source"],
        "timestamp":   meta["timestamp"],
    }

    return json.encode(output)

from fastapi import FastAPI, HTTPException, status
from pydantic import BaseModel
 
app = FastAPI()

#uvicorn main:app --reload
#http://127.0.0.1:8000/docs

# model
class Todo(BaseModel):
    id: int
    title: str
    done: bool = False
 
 
class TodoCreate(BaseModel):
    title: str
    done: bool = False
 
 
class TodoUpdate(BaseModel):
    title: str | None = None
    done: bool | None = None
 
 
#in memeory store
todos: list[Todo] = []
next_id = 1

#herlper 
def find_todo(todo_id: int) -> Todo | None:
    return next((t for t in todos if t.id == todo_id), None)

# Routes
 
@app.get("/todos")
def list_todos():
    return {"todos List": todos}
 
 
@app.post("/todos", status_code=status.HTTP_201_CREATED)
def create_todo(todo: TodoCreate):
    global next_id
    new_todo = Todo(id=next_id, **todo.model_dump())
    todos.append(new_todo)
    next_id += 1
    return {"todos list": new_todo}
 
@app.get("/todos/{todo_id}")
def get_todo(todo_id: int):
    todo = find_todo(todo_id)
    if todo is None:
        raise HTTPException(status_code=404, detail="todo not found")
    return {"todos": todo}
 
 
@app.patch("/todos/{todo_id}")
def update_todo(todo_id: int, update: TodoUpdate):
    todo = find_todo(todo_id)
    if todo is None:
        raise HTTPException(status_code=404, detail="todo not found")

    # get update date 
    update_data = update.model_dump(exclude_unset=True)
    # merge the new updates
    updated_todo = todo.model_copy(update=update_data)    
    # save back to list
    todos[todos.index(todo)] = updated_todo
    # return 
    return {"message": "Todo updated successfully", "data": updated_todo}

@app.delete("/todos/{todo_id}", status_code=status.HTTP_204_NO_CONTENT)
def delete_todo(todo_id: int):
    todo = find_todo(todo_id)
    if todo is None:
        raise HTTPException(status_code=404, detail="todo not found")
    # remove 
    todo.remove(todo)
    # return the updated todos
    return None
# TODO CLI - TASK MANAGER TO LEARN GO

## The project

This project is commandline application to manage a TODO list. It provides n commands :
- add : adds a task to the list
- complete : marks a task as done
- list : shows the remaining/completed tasks

## TODO
- [x] Task struct = name string , is_completed boolean
- [ ] json writer / parser : Tasks struct are stored as a list in a json file

- [ ] add command : 2 arguments : name / is_completed (false by default)
- [ ] list command : reads and shows the content of the json file , 1 optional argument "-a" or "--all" , shows uncompleted AND completed tasks
- [ ] complete command : change the is_completed value of an uncompleted task to true
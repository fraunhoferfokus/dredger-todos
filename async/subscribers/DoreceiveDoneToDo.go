// Edit this file, as it is a specific for your service
package subscribers

import (
	"dredgerTodos/entities"
	"dredgerTodos/usecases/messages"
)

func DoReceiveDoneToDo(data entities.MsgDoneToDo) {
	// call your business logic here, e.g. located in usecases.*
	messages.DoneTodoMsg(data.Label, data.Id)
}


### Legend

- [Todo](#todo)
	- This is where planned features/tasks go. 
- [In Progress](#in-progress)
	- This is where tasks that are in active development go. Move tasks from todo here if you start a development branch for them. You should link the branch next to the root of the task, or as a description below it, or as the name of the task.
- [Completed](#completed)
	- This is where finished tasks go.
- [Suggestions](#suggestions)
	- This is where feature suggestions/ideas go, if they are deemed *worthy?* they get added to the todo list.

---

### Todo

- [ ] Physics
	- [ ] Raycasts
		- [ ] AABB
		- [ ] Voxel Grid
			- Just a line algorithm that steps through a voxel grid (Bresenham's line algorithm)
	- [ ] Collision
		- [ ] AABB
		- [ ] Voxel Grid
		- [ ] Box (has rotation too, use Quat object)
	- [ ] Rigidbody physics functions
	- [ ] Minkowski sum collision detection

- [ ] Release new version after previous ones are completed
	- No longer include `-alpha`, this will just be a minor version `v0.3.0`
	
- [ ] Searchable (Filtering, Queries)
	- Search system for bindings, settings, items, anything that is searchable
	- Probably create an interface that searchable things can implement
	- Or a collection interface who's implementation can speed up queries in the background with lookup tables
	- [ ] Autocomplete
	- [ ] Fuzzy string matching
	- [ ] Exact string matching
	- [ ] Combine search queries
	- [ ] Computer generate search queries 
		- like when you click on a category, to automatically search for the elements up in it
	- [ ] Exclude values
	- [ ] Search prefixes

---

### In Progress

- [ ] [Networking](https://github.com/StoneTrench/CovarexEngine/tree/networking)
	- Reliable layer on top of UDP
	- [x] Multiple network channels
		- Keep split packets, reliable packets, and reliable split packets separate, so they don't clutter up eachothers sliding windows.
		- Or for priority, to make sure certain packets.
		- Not all reliable packets need to be sent in the correct order.
	- [x] Reliable packets
		- [x] Receive
		- [x] Send
		- Arrive in order (using a sliding window to keep track of them)
		- Acknowledged when they arrive
		- Resend if they didn't get acknowledged
		- Possibly split them into ordered and disordered reliable packets
	- [ ] Split packet
		- [x] Receive
		- [ ] Send
		- Can be either reliable or unreliable
		- If a packet is too large to send in one piece
		- Reassembled at the destination and send upwards in one piece
	- [ ] Client and Server system

---

### Completed

- [x] Simplified registry
	- [x] It is not the job of the registry to keep track of the static numeric ids of resources, and most systems don't actually need anything like that.

---

### Suggestions

# TODO

- [x] Simplified registry
	- [x] It is not the job of the registry to keep track of the static numeric ids of resources, and most systems don't actually need anything like that.

- [ ] Networking
	- Reliable layer on top of UDP
	- [ ] Multiple network channels
		- Keep split packets, reliable packets, and reliable split packets separate, so they don't clutter up eachothers sliding windows.
		- Or for priority, to make sure certain packets.
		- Not all reliable packets need to be sent in the correct order.
	- [ ] Reliable packets
		- Arrive in order (using a sliding window to keep track of them)
		- Acknowledged when they arrive
		- Resend if they didn't get acknowledged
		- Possibly split them into ordered and disordered reliable packets
	- [ ] Split packet
		- Can be either reliable or unreliable
		- If a packet is too large to send in one piece
		- Reassembled at the destination and send upwards in one piece
	- [ ] Client and Server system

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

- [ ] Release new version after these are completed
	- No longer include `-alpha`, this will just be a minor version `v0.3.0`
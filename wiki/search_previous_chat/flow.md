** Payload Go backend send to FlaiBot service
{
	Conversation     string                  `json:"conversation"`
	UserPrompt       string                  `json:"user_prompt"`
	CheckRelevant    bool                    `json:"check_relevant"`
	MemberTimezone   []models.MemberTimezone `json:"member_timezone"`
	SenderName       string                  `json:"sender_name"`
	MessageCreatedAt int                     `json:"message_created_at"`
	GroupId          string                  `json:"group_id"`
}

Conversation - Last 20 messages in this group chat.
UserPrompt - The user's last message in this group chat.
CheckRelevant - A flag indicating whether the response should be dropped out if the relevance is below a certain limit.
MemberTimezone - Information about the group members (profile_id, profile_name, timezone).
SenderName - The name of the sender.
MessageCreatedAt - The timestamp when the message was created.
GroupId - The group id.

** Response from Vector DB

[
	SearchResult {
		BlurHash: string;
		CreatedAt: number;
		FromPersonId: string;
		GroupId: string;
		Text: string;
		MediaType: string;
		MediaUrl: string;
		MessageType: number; // 0: Text, 1: Reminder, 2: Image, ... 
		MimeType: string;
		ParentId: string;
		ProfileMentions: any[]; // You can replace 'any' with a specific type if necessary
		ReceiverId: string;
		SenderId: string;
		ThreadId: string;
		Thumbnail: string;
		UpdatedAt: number;
		_id: string;
		_score: number;
	}
]

example:
[
	{
		"BlurHash":"",
		"CreatedAt":1692167169578,
		"FromPersonId":"raDkMi1PRD2chPpB5j0qKg",
		"GroupId":"KJLsXBigSR6tVvSzYQxtlw",
		"Text": "I’ve lost all that chat history ", 
		"MediaType":"",
		"MediaUrl":"",
		"MessageType":0,
		"MimeType":"",
		"ParentId":"",
		"ProfileMentions":[],
		"ReceiverId":"KJLsXBigSR6tVvSzYQxtlw",
		"SenderId":"sVuQTaDhSP2tI3Twhkf6ag",
		"ThreadId":"",
		"Thumbnail":"",
		"UpdatedAt":1692167169578,
		_id":"Y2FhYjY5NjAtM2JmZC0xMQ==",
		"_score":0.61289394
	},
	{
		"BlurHash":"L168Q{]eVWpKyZDgRjo~:|yFkDMv",
		"CreatedAt":1692167169578,
		"FromPersonId":"raDkMi1PRD2chPpB5j0qKg",
		"GroupId":"KJLsXBigSR6tVvSzYQxtlw",
		"Text": "", 
		"MediaType":"image",
		"MediaUrl":"https://firebasestorage.googleapis.com/v0/b/glibchat-staging.appspot.com/o/media%2Fmessages%2Fimage_cropper_1692167167277.jpg?alt=media&token=0fYr2XnEN7RXpQwet17OT8X6lVoA98bJlYUuMM8BJBCYi21N4JTEBYQjyVKi0sDF",
		"MessageType":2, // 0: Text, 2: Image
		"MimeType":"",
		"ParentId":"",
		"ProfileMentions":[],
		"ReceiverId":"KJLsXBigSR6tVvSzYQxtlw",
		"SenderId":"sVuQTaDhSP2tI3Twhkf6ag",
		"ThreadId":"",
		"Thumbnail":"",
		"UpdatedAt":1692167169578,
		"_highlights":{"MediaUrl":"https://firebasestorage.googleapis.com/v0/b/glibchat-staging.appspot.com/o/media%2Fmessages%2Fimage_cropper_1692167167277.jpg?alt=media&token=0fYr2XnEN7RXpQwet17OT8X6lVoA98bJlYUuMM8BJBCYi21N4JTEBYQjyVKi0sDF"},
		_id":"Y2FhYjY5NjAtM2JmZC0xMQ==",
		"_score":0.61289394
	},
]

** Response from FlaiBot service
{
	"data": {
		"relevance": Float,
		"response": {
			"confidence": Float,
			"action": string,
			"search_query": string,
			"describe_action": string,
			"sender_profile_id": string,
			"group_id": string,
			"search_results": [
				{
					"createdAt": string,
					"fromPersonId": string,
					"senderId": string,
					"groupId": string,
					"messageType": int,
					"parentId": string,
					"profile_mentions": string,
					"receiverId": string,
					"text": string,
					"threadId": string,
					"updatedAt": int,
					"id": string,
					"score": Float,
					"media": {
						"url": string,
						"thumbnail": string,
						"blurhash": string,
					}
				}
			],
			"answer": string
		}
	}
}

data.relevance - The relevance between the user's question and FlaiBot's answer.
response.confidence - The confidence level of FlaiBot's answer.
response.action - The name of the function calling.
response.search_query - The user's search query (the last message text of the user).
response.describe_action - The description of the action.
response.sender_profile_id - The sender's profile id.
response.group_id - The group id.
response.answer - A canned answer message (for backward compatibility support).

response.search_results - A list of search results from the vector database.
response.search_results.score - The score from the vector database.
other fields in each search_result is same as normal message

** Response Go backend

dispatch type = 0

payload.messageType = 15 // search result type
payload.text - search result canned message title
payload.searchResults - The JSON serialized form of search_results.

payload : {
	..., // same as other message field
	"messageType":15,
	"text":"Found 2 results",
	"searchResults" : {
		resultsForId: "",
		count: 2,
		results : [
			{
				"createdAt":1692167169578,
				"fromPersonId":"raDkMi1PRD2chPpB5j0qKg",
				"groupId":"KJLsXBigSR6tVvSzYQxtlw",
				"text": "I’ve lost all that chat history ",
				"media":{
					"url":"",
					"thumbnail":"",
					"blurHash":"",
				},
				"messageType":0,
				"parentId":"",
				"profile_mentions":[],
				"receiverId":"KJLsXBigSR6tVvSzYQxtlw",
				"senderId":"sVuQTaDhSP2tI3Twhkf6ag",
				"threadId":"",
				"updatedAt":1692167169578,
				_id":"Y2FhYjY5NjAtM2JmZC0xMQ==",
				"_score":0.61289394
			},
			{
				"createdAt":1692167169578,
				"fromPersonId":"raDkMi1PRD2chPpB5j0qKg",
				"groupId":"KJLsXBigSR6tVvSzYQxtlw",
				"text": "", 
				"media":{
					"url":"https://firebasestorage.googleapis.com/v0/b/glibchat-staging.appspot.com/o/media%2Fmessages%2Fimage_cropper_1692167167277.jpg?alt=media&token=0fYr2XnEN7RXpQwet17OT8X6lVoA98bJlYUuMM8BJBCYi21N4JTEBYQjyVKi0sDF",
					"thumbnail":"",
					"blurHash":"L168Q{]eVWpKyZDgRjo~:|yFkDMv",
				},
				"messageType":2, // 0: Text, 2: Image
				"parentId":"",
				"profile_mentions":[],
				"receiverId":"KJLsXBigSR6tVvSzYQxtlw",
				"senderId":"sVuQTaDhSP2tI3Twhkf6ag",
				"threadId":"",
				"updatedAt":1692167169578,
				_id":"Y2FhYjY5NjAtM2JmZC0xMQ==",
				"_score":0.61289394
			},
		]
	}
}
export namespace whatsapp {
	
	export class ChatItem {
	    jid: string;
	    name: string;
	    chat_type: string;
	    last_message: string;
	    unread_count: number;
	    updated_at: number;
	
	    static createFrom(source: any = {}) {
	        return new ChatItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jid = source["jid"];
	        this.name = source["name"];
	        this.chat_type = source["chat_type"];
	        this.last_message = source["last_message"];
	        this.unread_count = source["unread_count"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class MessageItem {
	    id: string;
	    message: string;
	    sender: string;
	    is_from_me: boolean;
	    status: string;
	    timestamp: number;
	    media_type: string;
	    media_url: string;
	    media_path: string;
	
	    static createFrom(source: any = {}) {
	        return new MessageItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.message = source["message"];
	        this.sender = source["sender"];
	        this.is_from_me = source["is_from_me"];
	        this.status = source["status"];
	        this.timestamp = source["timestamp"];
	        this.media_type = source["media_type"];
	        this.media_url = source["media_url"];
	        this.media_path = source["media_path"];
	    }
	}

}


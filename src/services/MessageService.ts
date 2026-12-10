export enum MessageType {
  Info,
  Success,
  Warning,
  Error
}

export interface Message {
  id: string;
  type: MessageType;
  text: string;
}

const InfoDelay = 2000;
const SuccessDelay = 2500;
const WarningDelay = 5000;

class MessageService {
  private messages: Message[] = [];
  private nextId = 0;
  private timers = new Map<string, ReturnType<typeof setTimeout>>();

  public addMessage(input: Omit<Message, 'id'>, dismiss: (id: string) => void): Message[] {
    const message = { ...input, id: String(++this.nextId) };
    this.messages = [...this.messages, message];

    let delay: number | undefined;
    switch (message.type) {
      case MessageType.Info:
        delay = InfoDelay;
        break;
      case MessageType.Success:
        delay = SuccessDelay;
        break;
      case MessageType.Warning:
        delay = WarningDelay;
        break;
    }
    if (delay !== undefined) {
      this.timers.set(message.id, setTimeout(() => dismiss(message.id), delay));
    }

    return this.messages;
  }

  public removeMessage(id: string): Message[] {
    const timer = this.timers.get(id);
    if (timer !== undefined) {
      clearTimeout(timer);
      this.timers.delete(id);
    }
    this.messages = this.messages.filter((message) => message.id !== id);
    return this.messages;
  }

  public getMessages(): Message[] {
    return this.messages;
  }

  public getLastMessage(): Message {
    return this.getMessages()[this.getMessages().length - 1];
  }
}

export default new MessageService();

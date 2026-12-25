import { type Message, ProduceAcks, Producer } from '@platformatic/kafka';

/** Copies records to `<topic>.<group>.dead` with their key, headers and value unchanged. */
export function createDeadLetters(brokers: string[], group: string) {
  const producer = new Producer({ clientId: group, bootstrapBrokers: brokers });
  return {
    async send({ topic, key, value, headers }: Message) {
      await producer.send({
        acks: ProduceAcks.ALL,
        messages: [
          {
            topic: `${topic}.${group}.dead`,
            headers,
            // Absent stays absent: an empty buffer would be a different record.
            ...(key && { key }),
            ...(value && { value }),
          },
        ],
      });
    },
    close: () => producer.close(),
  };
}

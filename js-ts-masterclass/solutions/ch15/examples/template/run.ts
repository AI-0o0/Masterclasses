type EventName<Resource extends string> =
  `${Resource}.created` | `${Resource}.deleted`;
const event: EventName<"account"> = "account.created";
console.log(event);

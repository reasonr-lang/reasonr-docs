# A patient rates a visit

After a visit has happened, its patient may rate it from 1 to 5 stars with `Rate(stars int)` on the appointment, once. The rating shows on the appointment's card as `rating int?` (none until rated).

- Only the visit's own patient may rate it.
- Only a visited appointment can be rated: in another state the request is refused with the standard `wrongState` error.
- A rating outside 1 to 5 is refused with `badRating`; a second rating with `alreadyRated`.

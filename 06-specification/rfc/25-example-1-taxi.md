## 25. Example 1: taxi

A customer orders a taxi, an external service matches a driver, the driver gets an offer with a timeout and accepts or declines it, and after the ride the payment goes through. There are queries, a projection for the dispatcher, screens, uniqueness and sensitive data.

The taxi is two bounded contexts (§23):

- **`Ordering`** — the customer, staff and the order: price, status, cancellation, payment, the dispatcher board;
- **`Dispatch`** — the driver and the trip: driver matching, offers, the ride.

Each bounded context has its own model and its own types (money, a point, a car class). They are connected only by ACLs (§23.2): on `on Ordering.Order.placed`, `Dispatch` opens a trip with the same uuid as the order and translates its data into its own types; on `on Dispatch.Trip.driverAssigned` and other trip events, `Ordering` keeps the order status. A Keycloak user (module `Auth`) is a customer with the same identifier: `actor Auth.User as Customer`.

### 25.1. Types and roles

```rr from=compiler:examples/taxi/src/contexts/Ordering/types.rr
# taxi/contexts/Ordering/types.rr

role admin
role support
role dispatcher
role matching
role payments

## Tips for the driver after a paid ride
feature tips(since: date"2026-11-07")

enum OrderStatus
  searching
  offered
  assigned
  completed
  paid
  unpaid
  cancelled
  noDrivers

enum CarClass
  economy
  comfort

enum Currency
  rub

value Money
  amount decimal
  currency Currency
  check(amount >= 0)

value GeoPoint
  lat float
  lon float
  check(lat >= -90 && lat <= 90)
  check(lon >= -180 && lon <= 180)

value Route
  from GeoPoint
  to GeoPoint
  distanceKm float

value OrderRow
  orderId Order.Id
  status OrderStatus
  price Money
  placedAt timestamp

value OrderCard
  status OrderStatus
  price Money
  driver AssignedDriver?
  tip Money?

value AssignedDriver
  name string
  plate string

value BoardRow
  orderId Order.Id
  status OrderStatus
  driverName string?
  plate string?

value CustomerProfile
  phone string?
  blocked bool

value HomeAddress
  address string?

value StaffProfile
  name string
  email string?

## Fields are named like the parameters of Order.Edit, so the edit form fills itself
value OrderDetails
  orderId Order.Id
  status OrderStatus
  orderRoute Route
  requestedClass CarClass
  price Money
  placedAt timestamp
  driverName string?

value CustomerRow
  customerId Customer.Id
  phone string?
```

### 25.2. Customer

```rr from=compiler:examples/taxi/src/contexts/Ordering/customer.rr
# taxi/contexts/Ordering/customer.rr

actor Customer
  id uuid
  @sensitive phone string?
  blocked bool
  activeOrder Order.Id?
  homeAddress string?

  @unique(phoneTaken)
  index byPhone(phone)

  ## Sign up
  @mcp("Sign up")
  command(self) SignUp(@sensitive phoneNumber string)
    if [id]
      alreadyRegistered()
      return
    signedUp(phoneNumber: phoneNumber)

  ## Become a customer through a Keycloak account: an Auth user is a
  ## customer with the same identifier (auth.acl.rr)
  @mcp("Become a customer through a Keycloak account: an Auth user is a customer with the same identifier (auth.acl.rr)")
  command(self) Join(@sensitive phoneNumber string)
    if [id]
      alreadyRegistered()
      return
    joined(phoneNumber: phoneNumber)

  ## Home address, filled into new orders
  @mcp("Home address, filled into new orders")
  command(self) SetHome(address string)
    homeSet(address: address)

  ## Order a taxi. The client generates the order identifier; staff may
  ## also place an order for a customer.
  @mcp("Order a taxi. The client generates the order identifier; staff may also place an order for a customer.")
  command(self, admin, support) OrderTaxi(orderId Order.Id, orderRoute Route, requestedClass CarClass)
    if ![id]
      notRegistered()
    if blocked
      customerBlocked()
    if activeOrder != none
      alreadyHasOrder(orderId: activeOrder)
    if hasErrors
      return
    orderStarted(orderId: orderId)
    [orderId].place(customerId: id, orderRoute: orderRoute, requestedClass: requestedClass)

  ## Delete personal data
  @mcp(hidden)
  command(self, support) Forget()
    if activeOrder != none
      hasActiveOrder()
      return
    forget(id)
    forgotten()

  command orderFinished(orderId Order.Id)
    if activeOrder == orderId
      orderClosed()

  command orderUnpaid(orderId Order.Id)
    blockedForDebt(orderId: orderId)

  event signedUp(@sensitive phoneNumber string?)
    phone = phoneNumber

  event joined(@sensitive phoneNumber string?)
    phone = phoneNumber

  event homeSet(address string)
    homeAddress = address

  event orderStarted(orderId Order.Id)
    activeOrder = orderId

  event orderClosed()
    activeOrder = none

  event blockedForDebt(orderId Order.Id)
    blocked = true
    activeOrder = none

  event forgotten()

  error alreadyRegistered
  error notRegistered
  error customerBlocked
  error alreadyHasOrder(orderId Order.Id)
  error hasActiveOrder
  error phoneTaken

  @mcp("The signed-in customer's phone and whether they are blocked.")
  query(Customer) Profile() CustomerProfile
    let c = [me]
    if c == none
      notRegistered()
      return
    return CustomerProfile(phone: c.phone, blocked: c.blocked)

  @mcp("The signed-in customer's home address, if they set one.")
  query(Customer) Home() HomeAddress
    let c = [me]
    if c == none
      return HomeAddress(address: none)
    return HomeAddress(address: c.homeAddress)

  ## Find a customer by phone
  @mcp("Find a customer by phone")
  query(admin, support) FindByPhone(@sensitive phoneNumber string) list<CustomerRow>
    return [Customer]
      .where(phone == phoneNumber)
      .limit(10)
      .select(CustomerRow(customerId: id, phone: phone))
```

### 25.3. Order: bounded context Ordering

```rr from=compiler:examples/taxi/src/contexts/Ordering/order.rr
# taxi/contexts/Ordering/order.rr
# The order as the customer and staff see it: placing, price, status,
# cancellation, payment. Driver matching and the ride are run by the trip of
# bounded context Dispatch: its progress comes through the ACL
# (dispatch.acl.rr).

aggregate Order
  id uuid
  status OrderStatus
  customer Customer.Id?
  route Route
  carClass CarClass
  price Money
  driverName string?
  driverPlate string?
  placedAt timestamp
  tip Money?

  index byCustomer(customer, desc(placedAt))
  index byStatus(status, desc(placedAt))

  # ---------- rules ----------

  ## Rate per kilometer. An extension may override it.
  rule perKmRate(requestedClass CarClass) decimal
    if requestedClass == comfort
      return 45
    return 30

  # ---------- commands ----------

  ## The customer places the order (Customer.OrderTaxi); Dispatch starts
  ## matching a driver on the placed event (its ACL is Dispatch/ordering.acl.rr)
  command place(customerId Customer.Id, orderRoute Route, requestedClass CarClass)
    if [id]
      orderAlreadyExists()
      return
    let perKm = perKmRate(requestedClass: requestedClass)
    let orderPrice = Money(amount: 100 + perKm * decimal(orderRoute.distanceKm), currency: rub)
    placed(
      customerId: customerId,
      orderRoute: orderRoute,
      requestedClass: requestedClass,
      orderPrice: orderPrice,
      at: now,
    )
    writeMart()
    orderPlaced(orderId: id, price: orderPrice)

  ## The payment service answers: the money is captured
  command(payments) PaymentCaptured(transactionId string)
    if status != completed
      return
    paymentReceived(transactionId: transactionId)
    writeMart()
    [customer]?.orderFinished(orderId: id)
    receipt(orderId: id, amount: price, to: customer)

  ## The payment service answers: declined
  command(payments) PaymentDeclined(reason string)
    if status != completed
      return
    paymentFailed(reason: reason)
    writeMart()
    [customer]?.orderUnpaid(orderId: id)
    paymentProblem(orderId: id, reason: reason, to: customer)

  ## Tips for the driver after a paid ride, under flag tips
  @mcp("Tips for the driver after a paid ride, under flag tips")
  command(customer) LeaveTip(amount Money)
    if tips
      if status != paid
        cannotTip(currentStatus: status)
        return
      tipped(amount: amount)                   # Dispatch tells the driver
    else
      tipsDisabled()

  ## Change the route and class while no driver is found
  @mcp("Change the route and class while no driver is found")
  command(admin, support) Edit(orderRoute Route, requestedClass CarClass)
    if status != searching
      cannotEdit(currentStatus: status)
      return
    let perKm = perKmRate(requestedClass: requestedClass)
    edited(
      orderRoute: orderRoute,
      requestedClass: requestedClass,
      orderPrice: Money(amount: 100 + perKm * decimal(orderRoute.distanceKm), currency: rub),
    )
    writeMart()

  ## Cancelling an order by the customer, support or an administrator;
  ## Dispatch releases the offer and the driver on the orderCancelled event
  @mcp("Cancelling an order by the customer, support or an administrator; Dispatch releases the offer and the driver on the orderCancelled event")
  command(customer, support, admin) Cancel(reason string)
    if status !in [searching, offered, assigned]
      cannotCancel(currentStatus: status)
      return
    orderCancelled(reason: reason, at: now)
    writeMart()
    [customer]?.orderFinished(orderId: id)

  ## The dispatcher board row is written whole, from the order fields
  command writeMart()
    OrderMart(id: OrderMart.Id(id), status: status, driverName: driverName, plate: driverPlate, placedAt: placedAt)

  # ---------- matching and ride progress (dispatch.acl.rr) ----------

  ## An offer is sent to a driver
  command markOffered()
    offerPending()
    writeMart()

  ## The driver declined or did not answer; matching goes on
  command resumeSearch()
    searchResumed()
    writeMart()

  command confirmDriver(assignedName string, assignedPlate string)
    driverConfirmed(assignedName: assignedName, assignedPlate: assignedPlate)
    writeMart()
    driverOnTheWay(orderId: id, to: customer)

  command failSearch()
    searchExhausted()
    writeMart()
    [customer]?.orderFinished(orderId: id)
    noDriversAvailable(orderId: id, to: customer)

  ## The ride is over: charge the payment
  command finishRide()
    rideFinished()
    writeMart()
    Payments.charge(paymentId: id, amount: price)

  # ---------- events ----------

  event placed(customerId Customer.Id, orderRoute Route, requestedClass CarClass, orderPrice Money, at timestamp)
    customer = customerId
    route = orderRoute
    carClass = requestedClass
    price = orderPrice
    placedAt = at
    status = searching

  event offerPending()
    status = offered

  event searchResumed()
    status = searching

  event driverConfirmed(assignedName string, assignedPlate string)
    driverName = assignedName
    driverPlate = assignedPlate
    status = assigned

  event searchExhausted()
    status = noDrivers

  event rideFinished()
    status = completed

  event paymentReceived(transactionId string)
    status = paid

  event paymentFailed(reason string)
    status = unpaid

  event tipped(amount Money)
    tip = amount

  event edited(orderRoute Route, requestedClass CarClass, orderPrice Money)
    route = orderRoute
    carClass = requestedClass
    price = orderPrice

  event orderCancelled(reason string, at timestamp)
    status = cancelled

  # ---------- notifications and errors ----------

  notification orderPlaced(orderId Order.Id, price Money)
  notification driverOnTheWay(orderId Order.Id)
  notification noDriversAvailable(orderId Order.Id)
  notification receipt(orderId Order.Id, amount Money)
  notification paymentProblem(orderId Order.Id, reason string)

  error orderAlreadyExists
  error cannotCancel(currentStatus OrderStatus)
  error cannotEdit(currentStatus OrderStatus)
  error orderNotFound
  error tipsDisabled
  error cannotTip(currentStatus OrderStatus)

  # ---------- queries ----------

  ## My orders, newest first
  @mcp("My orders, newest first")
  query(Customer) MyOrders(pageReq PageRequest) page<OrderRow>
    return [Order]
      .where(customer == me)
      .sort(desc(placedAt))
      .page(pageReq)
      .select(OrderRow(orderId: id, status: status, price: price, placedAt: placedAt))

  ## Order card
  @mcp("Order card")
  query(Customer) Card(orderId Order.Id) OrderCard
    let o = [orderId]
    if o == none || o.customer != me
      orderNotFound()
      return
    let driverInfo AssignedDriver? = none
    if o.driverName != none
      driverInfo = AssignedDriver(name: o.driverName, plate: o.driverPlate ?? "")
    let tipAmount Money? = none
    if tips
      tipAmount = o.tip
    return OrderCard(status: o.status, price: o.price, driver: driverInfo, tip: tipAmount)

  ## Orders by status, newest first
  @mcp("Orders by status, newest first")
  query(admin, support) List(wanted OrderStatus = searching, pageReq PageRequest) page<OrderRow>
    return [Order]
      .where(status == wanted)
      .sort(desc(placedAt))
      .page(pageReq)
      .select(OrderRow(orderId: id, status: status, price: price, placedAt: placedAt))

  ## The whole order
  @mcp("The whole order")
  query(admin, support) Details(orderId Order.Id) OrderDetails
    let o = [orderId]
    if o == none
      orderNotFound()
      return
    return OrderDetails(
      orderId: orderId,
      status: o.status,
      orderRoute: o.route,
      requestedClass: o.carClass,
      price: o.price,
      placedAt: o.placedAt,
      driverName: o.driverName,
    )
```

The matching and ride progress comes from `Dispatch` through the order's ACL (§23.2):

```rr from=compiler:examples/taxi/src/contexts/Ordering/dispatch.acl.rr
# taxi/contexts/Ordering/dispatch.acl.rr
# Dispatch matching and ride progress in the order's terms. The trip has the
# same uuid as the order.

acl Dispatch
  ## An offer is sent to a driver
  on Dispatch.Trip.offerSent
    [Order.Id(id)].markOffered()

  ## The driver declined or did not answer; matching goes on
  on Dispatch.Trip.driverSkipped
    [Order.Id(id)].resumeSearch()

  on Dispatch.Trip.driverAssigned
    [Order.Id(id)].confirmDriver(assignedName: assignedName, assignedPlate: assignedPlate)

  on Dispatch.Trip.searchFailed
    [Order.Id(id)].failSearch()

  ## The ride is over: charge the payment
  on Dispatch.Trip.rideCompleted
    [Order.Id(id)].finishRide()
```

### 25.4. Driver and matching: bounded context Dispatch

The driver, matching a driver for an order, offers and the trip are in bounded context `Dispatch`. Its types:

```rr from=compiler:examples/taxi/src/contexts/Dispatch/types.rr
# taxi/contexts/Dispatch/types.rr
# Dispatch's own types: money, a point and a car class are copies of the
# Ordering types, translated by the ACL (ordering.acl.rr).

enum DriverStatus
  offline
  free
  offered
  busy

enum OfferOutcome
  pending
  accepted
  declined
  expired
  withdrawn

enum CarClass
  economy
  comfort

enum Currency
  rub

value Money
  amount decimal
  currency Currency

value GeoPoint
  lat float
  lon float

value Car
  plate string
  model string
  carClass CarClass

value DriverInfo
  driverId Driver.Id
  name string
  plate string

value DriverState
  status DriverStatus
  currentTrip Trip.Id?
```

```rr from=compiler:examples/taxi/src/contexts/Dispatch/driver.rr
# taxi/contexts/Dispatch/driver.rr

actor Driver
  id uuid
  name string
  car Car
  status DriverStatus              # offline by default
  currentTrip Trip.Id?

  index byStatus(status, car.carClass)
  @unique(plateTaken)
  index byPlate(car.plate)

  @mcp("Registers a new driver with their car. Refused if the driver is already registered.")
  command(admin) Register(driverName string, driverCar Car)
    if [id]
      alreadyRegistered()
      return
    driverRegistered(driverName: driverName, driverCar: driverCar)

  @mcp("The signed-in driver starts taking orders.")
  command(self) GoOnline()
    if ![id]
      notRegistered()
    if status != offline
      alreadyOnline()
    if hasErrors
      return
    wentOnline()

  @mcp("The signed-in driver stops taking orders.")
  command(self) GoOffline()
    if status != free
      cannotGoOffline(currentStatus: status)
      return
    wentOffline()

  command offerTrip(tripId Trip.Id, pickup GeoPoint, fare Money)
    if status != free
      offerRejectedBusy(tripId: tripId)        # a fact: the driver is busy, the offer is not taken
      [tripId].driverDeclined(driverId: id)    # the trip goes to the next driver
      return
    tripOffered(tripId: tripId)
    newOffer(tripId: tripId, pickup: pickup, fare: fare, to: id)

  ## Accept the offered order
  @mcp("Accept the offered order")
  command(self) Accept()
    if status != offered || currentTrip == none
      noActiveOffer()
      return
    offerAccepted()
    [currentTrip].assignDriver(driverId: id, assignedName: name, assignedPlate: car.plate)  # an order error cancels offerAccepted too

  ## Decline the offered order
  @mcp("Decline the offered order")
  command(self) Decline()
    if status != offered || currentTrip == none
      noActiveOffer()
      return
    offerDeclined()
    [currentTrip].driverDeclined(driverId: id)

  command withdrawOffer(tripId Trip.Id)
    if status != offered || currentTrip != tripId
      return
    offerWithdrawn()
    offerCancelled(tripId: tripId, to: id)

  ## Finish the ride
  @mcp("Finish the ride")
  command(self) FinishRide()
    if status != busy || currentTrip == none
      noActiveRide()
      return
    rideFinished()
    [currentTrip].finishRide(driverId: id)

  command releaseTrip(tripId Trip.Id)
    if currentTrip != tripId
      return
    rideFinished()

  event driverRegistered(driverName string, driverCar Car)
    name = driverName
    car = driverCar

  event wentOnline()
    status = free

  event wentOffline()
    status = offline

  event tripOffered(tripId Trip.Id)
    status = offered
    currentTrip = tripId

  event offerAccepted()
    status = busy

  event offerRejectedBusy(tripId Trip.Id)    # an empty event — a fact for audit and analytics

  event offerDeclined()
    status = free
    currentTrip = none

  event offerWithdrawn()
    status = free
    currentTrip = none

  event rideFinished()
    status = free
    currentTrip = none

  notification newOffer(tripId Trip.Id, pickup GeoPoint, fare Money)
  notification offerCancelled(tripId Trip.Id)

  error alreadyRegistered
  error notRegistered
  error alreadyOnline
  error cannotGoOffline(currentStatus DriverStatus)
  error noActiveOffer
  error noActiveRide
  error plateTaken
  error driverNotFound

  ## The current driver's state
  @mcp("The current driver's state")
  query(Driver) MyState() DriverState
    let d = [me]
    if d == none
      notRegistered()
      return
    return DriverState(status: d.status, currentTrip: d.currentTrip)

  ## Free drivers for the dispatcher
  @mcp("Free drivers for the dispatcher")
  query(dispatcher) FreeDrivers(wantedClass CarClass, pageReq PageRequest) page<DriverInfo>
    return [Driver]
      .where(status == free && car.carClass == wantedClass)
      .page(pageReq)
      .select(DriverInfo(driverId: id, name: name, plate: car.plate))

  query info(driverId Driver.Id) DriverInfo
    let d = [driverId]
    if d == none
      driverNotFound()
      return
    return DriverInfo(driverId: driverId, name: d.name, plate: d.car.plate)
```

The trip is a `Dispatch` aggregate with its own fields, events and types. The ACL opens it on an order event (`on Ordering.Order.placed`), and it has the same uuid as the order; `Ordering` learns about the matching and ride progress with its own ACL from the trip events (§25.3):

```rr from=compiler:examples/taxi/src/contexts/Dispatch/trip.rr
# taxi/contexts/Dispatch/trip.rr
# The trip: driver matching, offers, the ride. It opens for an Ordering order
# (ordering.acl.rr) and knows about it only what the ACL passed. Offers to
# drivers are the inner entity Trip.Offer (trip.offer.rr).

enum TripStage
  searching
  offered
  assigned
  completed
  noDrivers
  cancelled

aggregate Trip
  id uuid
  stage TripStage
  pickup GeoPoint
  carClass CarClass
  fare Money
  driver Driver.Id?
  candidate Driver.Id?
  searchTimer Timer.Id?
  offerTimer Timer.Id?
  searchRetries int

  ## The stages a trip goes through (§15.1): a final stage has no key
  machine(stage, [
    searching: [offered, noDrivers, cancelled],
    offered: [searching, assigned, cancelled],
    assigned: [completed, cancelled],
    noDrivers: [cancelled],
  ])

  # ---------- the order (ordering.acl.rr) ----------

  command open(pickupPoint GeoPoint, requestedClass CarClass, price Money)
    searchOpened(pickupPoint: pickupPoint, requestedClass: requestedClass, tripFare: price)
    findDriver()

  command update(pickupPoint GeoPoint, requestedClass CarClass, price Money)
    searchUpdated(pickupPoint: pickupPoint, requestedClass: requestedClass, tripFare: price)

  command close()
    cancel(searchTimer)
    cancel(offerTimer)
    closeOffer(result: withdrawn)
    [candidate]?.withdrawOffer(tripId: id)
    [driver]?.releaseTrip(tripId: id)
    rideCancelled(tripId: id, to: driver)
    dispatchClosed()

  command tip(amount Money)
    tipReceived(tripId: id, amount: amount, to: driver)

  # ---------- matching ----------

  ## Drivers already offered the trip are not matched again
  command findDriver()
    let offered set<Driver.Id> = []
    for o in [Offer]
      if o.driver != none
        offered = offered.with(o.driver)
    let timer = schedule(at: now + 60s, run: searchTimedOut())
    Matching.findDriver(tripId: id, pickup: pickup, requestedClass: carClass, exclude: offered, timeout: timer)
    searchStarted(timer: timer)

  ## The matching service answers: a driver is found.
  ## The offer goes to the driver as the last step: if the driver is busy,
  ## they return the order at once (driverDeclined), and matching the next driver starts.
  command(matching) DriverFound(driverId Driver.Id)
    if ![id] || stage != searching
      return                                   # no trip or it is closed: a stale answer
    cancel(searchTimer)
    let timer = schedule(at: now + 20s, run: expireOffer(driverId: driverId))
    [new Offer.Id].open(offeredTo: driverId)
    offerSent(driverId: driverId, timer: timer)
    [driverId].offerTrip(tripId: id, pickup: pickup, fare: fare)

  ## The matching service answers: no drivers
  command(matching) NoDriverFound()
    if ![id] || stage != searching
      return
    cancel(searchTimer)
    giveUp()

  ## The search gave no result in time: start over, give up after three attempts
  command searchTimedOut()
    if stage != searching
      return
    if searchRetries >= 3
      giveUp()
      return
    searchRetried()
    findDriver()

  command giveUp()
    searchFailed(at: now)

  command searchAgain(skipped Driver.Id)
    driverSkipped(driverId: skipped)
    findDriver()

  command expireOffer(driverId Driver.Id)
    if stage != offered || candidate != driverId
      return
    closeOffer(result: expired)
    [driverId].withdrawOffer(tripId: id)
    searchAgain(skipped: driverId)

  ## The driver declined the offer or was busy
  command driverDeclined(driverId Driver.Id)
    if stage != offered || candidate != driverId
      return
    cancel(offerTimer)
    closeOffer(result: declined)
    searchAgain(skipped: driverId)

  ## The driver's answer to the open offer
  command closeOffer(result OfferOutcome)
    for o in [Offer]
      if o.outcome == pending
        [o.id].close(result: result)

  # ---------- the ride ----------

  command assignDriver(driverId Driver.Id, assignedName string, assignedPlate string)
    if stage != offered || candidate != driverId
      offerNoLongerValid()
      return
    cancel(offerTimer)
    closeOffer(result: accepted)
    driverAssigned(driverId: driverId, assignedName: assignedName, assignedPlate: assignedPlate)

  command finishRide(driverId Driver.Id)
    if stage != assigned || driver != driverId
      rideNotActive()
      return
    rideCompleted(at: now)

  # ---------- events ----------

  event searchOpened(pickupPoint GeoPoint, requestedClass CarClass, tripFare Money)
    pickup = pickupPoint
    carClass = requestedClass
    fare = tripFare
    stage = searching

  event searchUpdated(pickupPoint GeoPoint, requestedClass CarClass, tripFare Money)
    pickup = pickupPoint
    carClass = requestedClass
    fare = tripFare

  event searchStarted(timer Timer.Id)
    searchTimer = timer

  event searchRetried()
    searchRetries = searchRetries + 1

  event offerSent(driverId Driver.Id, timer Timer.Id)
    candidate = driverId
    offerTimer = timer
    searchTimer = none
    stage = offered

  event driverSkipped(driverId Driver.Id)
    candidate = none
    offerTimer = none
    stage = searching

  event driverAssigned(driverId Driver.Id, assignedName string, assignedPlate string)
    driver = driverId
    candidate = none
    offerTimer = none
    stage = assigned

  event rideCompleted(at timestamp)
    stage = completed

  event searchFailed(at timestamp)
    stage = noDrivers
    searchTimer = none

  event dispatchClosed()
    stage = cancelled
    searchTimer = none
    offerTimer = none

  notification rideCancelled(tripId Trip.Id)
  notification tipReceived(tripId Trip.Id, amount Money)

  error offerNoLongerValid
  error rideNotActive
```

Offers to drivers are an inner entity of the trip (§10.7): their own identity inside the trip, stored in its document:

```rr from=compiler:examples/taxi/src/contexts/Dispatch/trip.offer.rr
# taxi/contexts/Dispatch/trip.offer.rr

## An offer of the trip to a driver: its own identity inside the trip
entity Trip.Offer
  id sequence                      # offer number within the trip: 1, 2, 3…
  driver Driver.Id?
  outcome OfferOutcome             # pending until the driver answers

  command open(offeredTo Driver.Id)
    opened(offeredTo: offeredTo)

  command close(result OfferOutcome)
    if outcome != pending
      return
    closed(result: result)

  event opened(offeredTo Driver.Id)
    driver = offeredTo

  event closed(result OfferOutcome)
    outcome = result
```

The `Dispatch` ACL opens the trip on an order event: it translates money, the point and the class into `Dispatch` types (§23.2):

```rr from=compiler:examples/taxi/src/contexts/Dispatch/ordering.acl.rr
# taxi/contexts/Dispatch/ordering.acl.rr
# Ordering orders in Dispatch's terms: a trip with the same uuid as the
# order, its own money, point and class.

acl Ordering
  ## An order is placed: open a trip and start matching a driver
  on Ordering.Order.placed
    [Trip.Id(id)].open(
      pickupPoint: GeoPoint(lat: orderRoute.from.lat, lon: orderRoute.from.lon),
      requestedClass: CarClass(requestedClass),
      price: Money(amount: orderPrice.amount, currency: Currency(orderPrice.currency)),
    )

  ## The route and class changed while no driver was found
  on Ordering.Order.edited
    [Trip.Id(id)].update(
      pickupPoint: GeoPoint(lat: orderRoute.from.lat, lon: orderRoute.from.lon),
      requestedClass: CarClass(requestedClass),
      price: Money(amount: orderPrice.amount, currency: Currency(orderPrice.currency)),
    )

  ## The order is cancelled: withdraw the offer and release the driver
  on Ordering.Order.orderCancelled
    [Trip.Id(id)].close()

  ## The customer left a tip: tell the driver
  on Ordering.Order.tipped
    [Trip.Id(id)].tip(amount: Money(amount: amount.amount, currency: Currency(amount.currency)))
```

The matching service is an external system of this bounded context:

```rr from=compiler:examples/taxi/src/contexts/Dispatch/matching.rr
# taxi/contexts/Dispatch/matching.rr

external(matching) Matching
  request findDriver(tripId Trip.Id, pickup GeoPoint, requestedClass CarClass, exclude set<Driver.Id>, timeout Timer.Id)
```

### 25.5. Projection, external systems, screens

```rr from=compiler:examples/taxi/src/contexts/Ordering/board.rr
# taxi/contexts/Ordering/board.rr

## The dispatcher board: orders together with driver data
projection OrderMart
  id Order.Id                      # own type OrderMart.Id based on Order.Id
  status OrderStatus
  driverName string?
  plate string?
  placedAt timestamp

  index byStatus(status, placedAt)

  @mcp("The dispatcher's board: orders in the wanted status, oldest first, a page at a time.")
  query(dispatcher) Board(
    @mcp("Which orders to show, e.g. placed") wanted OrderStatus,
    pageReq PageRequest,
  ) page<BoardRow>
    return [OrderMart]
      .where(status == wanted)
      .sort(placedAt)
      .page(pageReq)
      .select(BoardRow(orderId: Order.Id(id), status: status, driverName: driverName, plate: plate))

external(payments) Payments
  request charge(paymentId Order.Id, amount Money)
```

Screens live in the bounded contexts of their data: the passenger's and the dispatcher board in `Ordering`, the driver's and the free drivers in `Dispatch`. Each app is in its own directory `apps/<App>/` (§23) and assembles screens of both bounded contexts:

```rr from=compiler:examples/taxi/src/contexts/Ordering/ui.rr
# taxi/contexts/Ordering/ui.rr
# Passenger screens (apps/Taxi) and the dispatcher board (apps/Dispatch); admin screens are in admin.rr (§22.3)

@title("Order a taxi")
screen NewOrder
  Form(Customer.OrderTaxi(orderId: new), onDone: MyOrder)  # the target is me; route and class are form fields

@title("My orders")
screen MyOrders
  List(Order.MyOrders, onOpen: MyOrder)          # pageReq is pagination
    status(StateBadge)                           # the tone follows the order's progress
    price
    placedAt

@title("Order")
screen MyOrder(orderId Order.Id)
  Card(Order.Card)                               # fields are automatic
    Actions
      Confirm(Order.Cancel, visible: status in [searching, offered, assigned])
      Edit(Order.LeaveTip, label: "Tip", visible: tips && status == paid)

@title("Profile")
screen Profile
  Edit(Customer.SignUp, label: "Sign up")
  Card(Customer.Profile)
    Actions
      Confirm(Customer.Forget)

@title("Become a customer")
screen JoinTaxi
  Form(Customer.Join)                            # the target is me: an Auth user acts as a customer

@title("Taxi customer")
screen TaxiAccount
  Card(Customer.Profile)

@title("Home")
screen Home
  Card(Customer.Home)
    Actions
      Edit(Customer.SetHome, label: "Change address")

@title("Order board")
screen Board
  Table(OrderMart.Board, live: true)             # wanted is a filter, pageReq is pagination; live: rereads on changes
```

```rr from=compiler:examples/taxi/src/contexts/Dispatch/ui.rr
# taxi/contexts/Dispatch/ui.rr
# Driver screens (apps/DriverApp), free drivers for the dispatcher (apps/Dispatch)
# and a new driver for the admin app (apps/Admin)

@title("Shift")
screen Shift
  Card(Driver.MyState)
    Actions
      Button(Driver.GoOnline, visible: status == offline)
      Button(Driver.GoOffline, visible: status == free)
      Button(Driver.Accept, visible: status == offered)
      Button(Driver.Decline, visible: status == offered)
      Button(Driver.FinishRide, visible: status == busy)

@title("Free drivers")
screen FreeDrivers
  Table(Driver.FreeDrivers)

@title("New driver")
screen NewDriver
  Form([new Driver.Id].Register)
```

Dispatch texts:

```rr from=compiler:examples/taxi/src/contexts/Dispatch/texts.en.rr
# taxi/contexts/Dispatch/texts.en.rr
# Dispatch texts in the apps' base language

texts en
  Trip.tipReceived "Tip {amount}"
```

```rr from=compiler:examples/taxi/src/apps/Taxi/app.rr
# taxi/apps/Taxi/app.rr

@title("Taxi") @language(en) @platforms(web, mobile)
app(Customer) Taxi
  Menu
    NewOrder
    MyOrders
    Profile
```

```rr from=compiler:examples/taxi/src/apps/DriverApp/app.rr
# taxi/apps/DriverApp/app.rr

@title("Driver") @language(en) @platforms(mobile)
app(Driver) DriverApp
  Menu
    Shift
```

```rr from=compiler:examples/taxi/src/apps/Dispatch/app.rr
# taxi/apps/Dispatch/app.rr

@title("Dispatch") @language(en)
app(dispatcher) Dispatch
  Menu
    Board
    FreeDrivers
```

### 25.6. What to notice

- **The order and the trip are different aggregates of different bounded contexts.** `Ordering.Order` and `Dispatch.Trip` are connected only by ACLs: `Dispatch` does not read the order status or call its commands — it learns about placing, changes, cancellation and tips from order events (`on Ordering.Order.orderCancelled` in `ordering.acl.rr`), and `Ordering` learns about matching and the ride from trip events (`dispatch.acl.rr`). Each bounded context declares its own money, point and car class; the ACL translates them with constructors and `CarClass(requestedClass)`.
- **ACL reactions come after the command.** ACL reactions run after the root command in event order, in the same unit of work: the order status goes through the same steps as the trip matching.
- **Offers are an inner entity of the trip.** `Trip.Offer` keeps whom each offer went to and how it ended; drivers of earlier offers are not matched again (`for o in [Offer]`). It is stored in the trip document.
- **A busy driver is not an error.** If the driver is already busy, `offerTrip` raises `offerRejectedBusy` and returns the trip with the `driverDeclined` command. The offer closes, and the trip goes straight to matching the next driver (`searchAgain`). The call to the driver comes last in `DriverFound`: the reentrant `driverDeclined` sees the offer already sent and cancels its timer.
- **A safety net.** If the matching service does not answer, after 60 seconds `searchTimedOut` starts the search again (up to three times).
- **Atomicity across aggregates and bounded contexts.** `Driver.Accept` raises `offerAccepted` and calls `Trip.assignDriver`, and the `Ordering` ACL assigns the driver to the customer's order. If the trip is already closed, no effect is applied.
- **`?.` instead of checks.** `[candidate]?.withdrawOffer(...)` and `[driver]?.releaseTrip(...)` do nothing if there is no driver.
- **Existence through `[id]`.** No "registered" flags are needed.
- **Uniqueness.** The customer phone and the car plate are declared unique in the model; the engine chooses the mechanism.
- **Sensitive data.** The customer phone is encrypted with the customer's key; `Forget` destroys the key.
- **An extension point.** `perKmRate` is a rule an extension may override.

# Doctors' leave

The administrator plans a doctor's leave with `PlanLeave(from date, to date)` on the doctor (both days included; `from` after `to` is refused, as an invalid argument or with an error `badPeriod`). A visit on a day of the doctor's leave is refused with `doctorOnLeave`, whoever books it.

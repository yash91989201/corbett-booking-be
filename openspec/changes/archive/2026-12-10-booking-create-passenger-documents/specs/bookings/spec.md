# Spec Delta

## MODIFIED Requirements

### Requirement: Passenger identity follows nationality rules

Each passenger SHALL have a name, gender, age, tourist type, nationality from the supplied list, and allowed identity type. India SHALL allow Aadhaar, passport, or PAN card. Other nationalities SHALL require passport. Aadhaar, when supplied, SHALL be the full 12-digit value. Passport and PAN values SHALL keep their accepted full values. Booking creation SHALL require an identity value for every passenger. Identity values SHALL be encrypted at rest. Protected identity reads SHALL return the full stored value for every identity type so authorized automation can use it.

#### Scenario: Passport or PAN identity is recorded
- **WHEN** an admin supplies a full passport or PAN value for an eligible passenger
- **THEN** the authorized identity response can return the value and ordinary booking responses, logs and errors omit it

#### Scenario: A protected read returns the full identity value
- **WHEN** an authorized caller reads the identity of a passenger with a stored Aadhaar, passport, or PAN value
- **THEN** the response returns the full decrypted value and the document images remain readable through the authorized document endpoint

#### Scenario: An identity value is omitted on creation
- **WHEN** an admin creates a booking without an identity value for a passenger
- **THEN** the system rejects the booking and reports the missing passenger identity

#### Scenario: Unsupported identity input is rejected
- **WHEN** an admin supplies a nationality absent from the list, a non-passport identity type for a non-Indian passenger, or an Aadhaar value that is not 12 digits
- **THEN** the system rejects that input and does not persist the unsupported data

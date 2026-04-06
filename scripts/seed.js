// MongoDB seed script
// Runs automatically when the mongo container starts for the first time
// Populates the employees collection with sample data for testing

db = db.getSiblingDB("company");

db.employees.drop();

db.employees.insertMany([
  {
    name: "Arjun Kumar",
    email: "arjun.kumar@company.com",
    department: "Engineering",
    active: true,
  },
  {
    name: "Priya Sharma",
    email: "priya.sharma@company.com",
    department: "Engineering",
    active: true,
  },
  {
    name: "Ravi Nair",
    email: "ravi.nair@company.com",
    department: "HR",
    active: true,
  },
  {
    name: "Sneha Patel",
    email: "sneha.patel@company.com",
    department: "Marketing",
    active: true,
  },
  {
    name: "Kiran Reddy",
    email: "kiran.reddy@company.com",
    department: "Engineering",
    active: false, // inactive — should NOT receive campaigns
  },
  {
    name: "Meera Iyer",
    email: "meera.iyer@company.com",
    department: "Finance",
    active: true,
  },
  {
    name: "Vikram Singh",
    email: "vikram.singh@company.com",
    department: "Marketing",
    active: true,
  },
]);

print("Seeded " + db.employees.countDocuments() + " employees.");
print("Active employees: " + db.employees.countDocuments({ active: true }));

// Seed email templates
db.email_templates.drop();

db.email_templates.insertMany([
  {
    name: "merry_christmas",
    subject: "Merry Christmas from HR Team!",
    title: "Season's Greetings",
    body: "Dear colleague,\n\nWishing you a very Merry Christmas and a Happy New Year!\n\nBest regards,\nHR Team",
    html_body: "<h2>Season's Greetings!</h2><p>Dear colleague,</p><p>Wishing you a very <strong>Merry Christmas</strong> and a <em>Happy New Year</em>!</p><p>Best regards,<br>HR Team</p>",
    sender_name: "HR Team",
    created_at: new Date(),
    updated_at: new Date(),
  },
  {
    name: "team_lunch",
    subject: "Friday Team Lunch Invitation",
    title: "Team Lunch This Friday",
    body: "Hi team,\n\nJoin us for our weekly team lunch this Friday at 1pm in the cafeteria.\n\nSee you there!\nHR Team",
    html_body: "<h2>Team Lunch This Friday</h2><p>Hi team,</p><p>Join us for our weekly team lunch this <strong>Friday at 1pm</strong> in the cafeteria.</p><p>See you there!<br>HR Team</p>",
    sender_name: "HR Team",
    created_at: new Date(),
    updated_at: new Date(),
  },
  {
    name: "welcome_new_employee",
    subject: "Welcome to the Team!",
    title: "Welcome Aboard",
    body: "Welcome to our company!\n\nWe're excited to have you on board.\n\nBest,\nManagement Team",
    html_body: "<h1>Welcome Aboard!</h1><p>Welcome to our company!</p><p>We're excited to have you on board.</p><p>Best,<br>Management Team</p>",
    sender_name: "Management Team",
    created_at: new Date(),
    updated_at: new Date(),
  },
]);

print("Seeded " + db.email_templates.countDocuments() + " email templates.");

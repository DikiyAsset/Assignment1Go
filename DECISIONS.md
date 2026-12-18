DECISIONS.md

1. Why did you choose a map instead of a slice?

I chose a map because every book and employee has a unique ID. It is easier to find an item by ID and check if it already exists. A map also makes searching faster.

2. Why did you use pointer receivers?

I used pointer receivers when I needed to change the original object. For example, when borrowing or returning a book, the IsBorrowed field needs to be updated.

3. How does interface dispatch work in your project?

In the Company package, I created an Employee interface with a GetDetails() method. Both FullTimeEmployee and PartTimeEmployee implement this method. This allows the company to work with different employee types through the same interface.

In the Shapes package, I also created a Shape interface with Area() and Perimeter() methods. Different shapes implement these methods, so I can calculate their area and perimeter using the same interface.

4. What would you change to preserve insertion order?

Go maps do not preserve insertion order. If I wanted to keep the original order, I would use a slice together with a map. The map would store the data, and the slice would keep the order of IDs.

5. What was your checkpoint and self-check?

I started by implementing the Library and Company packages and connecting them to the main menu. Then I implemented the Shapes and Bank packages. I tested adding, borrowing, and returning books, adding employees, calculating areas and perimeters, and performing bank transactions. I also checked how the program handles duplicate IDs, invalid input, and incorrect transactions.
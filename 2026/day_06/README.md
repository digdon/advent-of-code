# Day 6 - Obscured Airfield

Wow, that was a tough one. Involved a lot of stuff I didn't have any idea how to do.

Part 1 - I took the eccentricity route for this. The gist of it is, for every node, find the longest shortest path to every other node. The eccentricity of that node is that longest number. The node with the smallest eccentricity is the centre. Essentially, use BFS from a point to each other point and record the travelled distance. Record the longest value. It's O(n^2), so obviously pretty slow.

Part 2.... Oi.... I had no idea how to handle this one. And I had a lot of trouble understanding the description.

I first started with trilateration. I tried this several different ways and I just could get anything to work. I'm pretty sure I just don't understand how the algorithm works, and I think the fact two of my diamonds shared an edge made things much more complicated.

From there, I tried to figure out how to "draw the grid", with each light getting an x/y co-ordinate. I saw a comment on reddit that highlighted a very large amount of BFSing, starting with finding edges between corners. Once I figured that part out, it was just a matter of plotting the whole thing out, row by row, using edge paths as the far-left and far-right columns, finding the path between the two, and assigning each element in the path the co-ordinate.

I saw lots of reference to 8 possible rotations and/or flips and it took me a while to work out what that meant. Eventually I figured out that I can use pairs of adjacent corners in a variety of ways, like this:
* c1, c2
* c2, c1
* c1, c3
* c3, c1
* c2, c4
* c4, c2
* c3, c4
* c4, c3

Using those values as top-left and top-right (and then figuring out the bottom-left and bottom-right for each), we get every rotation and flipped version.

That wasn't terribly difficult, but I still wasn't getting the right answer. I thought that was all I had to do. Finally, what I had been seeing on reddit finally sunk in - not only do I need to rotate and/or flip the grid, I then may need to translate it.

So, for every version of the grid, I work out the grid points for lights 1, 2, and 3 and compare those to what we are given as the correct values. If the x and y differences for all three nodes are the same, we've got the right version of the grid.

Since we worked out the translation values in the previous step, we could then translate the entire grid and look up node 2026, but all we really need to do is grab node 2026 from the untranslated grid and just add diffX and diffY to it. Presto.

And this is only halfway through....
